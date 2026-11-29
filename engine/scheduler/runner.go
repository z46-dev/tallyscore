package scheduler

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/z46-dev/golog"
	"github.com/z46-dev/tallyscore/engine/config"
)

type checkResult struct {
	State   string         `json:"state"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

//go:embed runner.py
var pythonRunner string

// runChecks runs all checks in a scheduled group tree concurrently and waits for their individual timeouts.
func runChecks(ctx context.Context, log *golog.Logger, unit runUnit) {
	log.Infof("Running group %s (%s) with %d checks\n", unit.group.ID, unit.group.Name, len(unit.checks))

	var wg sync.WaitGroup
	for _, check := range unit.checks {
		wg.Go(func() {
			var (
				started time.Time = time.Now()
				result  checkResult
				err     error
			)

			if result, err = runCheck(ctx, check); err != nil {
				log.Errorf("Check %s (%s) error after %s: %v\n", check.ID, check.Name, time.Since(started).Round(time.Millisecond), err)
				return
			}

			var message string = result.Message
			if message == "" {
				message = "(no message)"
			}

			switch result.State {
			case "pass":
				log.Infof("Check %s (%s): %s - %s\n", check.ID, check.Name, result.State, message)
			case "error":
				log.Errorf("Check %s (%s): %s - %s\n", check.ID, check.Name, result.State, message)
			default:
				log.Warningf("Check %s (%s): %s - %s\n", check.ID, check.Name, result.State, message)
			}
		})
	}

	wg.Wait()
	log.Infof("Group %s complete\n", unit.group.ID)
}

// runCheck starts one Python check process and kills it when its configured timeout expires.
func runCheck(parent context.Context, check *config.CheckConfig) (result checkResult, err error) {
	var (
		ctx          context.Context
		cancel       context.CancelFunc
		data, stdout []byte
		python, path string
		cmd          *exec.Cmd
	)

	if data, err = json.Marshal(check.Data); err != nil {
		return
	}

	ctx, cancel = context.WithTimeout(parent, time.Duration(check.TimeoutSeconds)*time.Second)
	defer cancel()

	if python = "python3"; runtime.GOOS == "windows" {
		python = "python"
	}

	path = filepath.Join(config.Conf.Checks.PythonScriptDirectory, check.PythonScriptFile)
	cmd = exec.CommandContext(ctx, python, "-c", pythonRunner, path)
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = io.Discard

	if _, source, _, ok := runtime.Caller(0); ok {
		var sdkPath string = filepath.Clean(filepath.Join(filepath.Dir(source), "..", "..", "python", "src"))
		if _, err = os.Stat(sdkPath); err == nil {
			cmd.Env = append(os.Environ(), "PYTHONPATH="+sdkPath+string(os.PathListSeparator)+os.Getenv("PYTHONPATH"))
		}
	}

	if stdout, err = cmd.Output(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			result.State = "timeout"
			result.Message = "Check exceeded its timeout"
			err = nil
			return
		}

		err = fmt.Errorf("python check failed: %w", err)
		return
	}

	if err = json.Unmarshal(stdout, &result); err != nil {
		err = fmt.Errorf("python check returned invalid result: %w", err)
		return
	}

	switch result.State {
	case "pass", "warn", "fail", "error", "timeout":
	default:
		err = fmt.Errorf("python check returned unknown state %q", result.State)
	}

	return
}
