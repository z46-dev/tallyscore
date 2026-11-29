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

	"github.com/gofiber/fiber/v3/log"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
)

type checkResult struct {
	State   string         `json:"state"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

//go:embed runner.py
var pythonRunner string

// runChecks runs all checks in a scheduled group tree concurrently and waits for their individual timeouts.
func runChecks(ctx context.Context, unit runUnit) {
	var wg sync.WaitGroup
	for _, check := range unit.checks {
		wg.Go(func() {
			var (
				result  checkResult
				details []byte
				score   float64
				err     error
			)

			if result, err = runCheck(ctx, check); err != nil {
				result.State = "error"
				result.Message = err.Error()
			}

			if details, err = json.Marshal(result.Details); err != nil {
				result.State = "error"
				result.Message = "Could not serialize check details: " + err.Error()
				details = []byte("null")
			}

			score = scoreForResult(check.config.Scoring, result.State)
			if err = db.RecordCheckResult(db.CheckResult{
				TeamID:    check.teamID,
				CheckID:   check.id,
				Timestamp: time.Now().UTC(),
				Result:    result.State,
				Message:   result.Message,
				Details:   string(details),
				Score:     score,
			}); err != nil {
				log.Errorf("Could not record check %s result: %v\n", check.id, err)
			}
		})
	}

	wg.Wait()
}

// scoreForResult returns the configured points for a check outcome.
func scoreForResult(scoring *config.CheckScoringConfig, state string) (score float64) {
	if scoring == nil {
		return
	}

	switch state {
	case "pass":
		score = scoring.Pass
	case "warn":
		score = scoring.Warn
	case "fail":
		score = scoring.Fail
	case "error":
		score = scoring.Error
	case "timeout":
		score = scoring.Timeout
	}

	return
}

// runCheck starts one Python check process and kills it when its configured timeout expires.
func runCheck(parent context.Context, check scheduledCheck) (result checkResult, err error) {
	var (
		ctx          context.Context
		cancel       context.CancelFunc
		data, stdout []byte
		python, path string
		cmd          *exec.Cmd
	)

	if data, err = json.Marshal(check.data); err != nil {
		return
	}

	ctx, cancel = context.WithTimeout(parent, time.Duration(check.config.TimeoutSeconds)*time.Second)
	defer cancel()

	if python = "python3"; runtime.GOOS == "windows" {
		python = "python"
	}

	path = filepath.Join(config.Conf.Checks.PythonScriptDirectory, check.config.PythonScriptFile)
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
