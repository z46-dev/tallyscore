package config

import (
	"fmt"

	"github.com/z46-dev/goconf"
)

type SchedulingMergeStrategy string

type (
	GroupScheduleKind string

	ChecksConfig struct {
		PythonScriptDirectory   string                  `json:"python_script_directory"`
		SchedulingMergeStrategy SchedulingMergeStrategy `json:"scheduling_merge_strategy" default:"never"`
		Groups                  map[string]*GroupConfig `json:"groups"`
	}

	GroupScheduleConfig struct {
		Kind           GroupScheduleKind `json:"kind"`
		WindowSeconds  int               `json:"window_seconds"`
		CronExpression string            `json:"cron_expression,omitempty"`
	}

	GroupConfig struct {
		ID          string                  `json:"-"`
		Name        string                  `json:"name"`
		Description string                  `json:"description"`
		Schedule    *GroupScheduleConfig    `json:"schedule,omitempty"`
		Groups      map[string]*GroupConfig `json:"groups,omitempty"`
		Checks      map[string]*CheckConfig `json:"checks,omitempty"`
		Data        map[string]any          `json:"data,omitempty"`
	}

	CheckScoringConfig struct {
		Pass    float64 `json:"pass"`
		Fail    float64 `json:"fail"`
		Error   float64 `json:"error"`
		Warn    float64 `json:"warn"`
		Timeout float64 `json:"timeout"`
	}

	CheckConfig struct {
		ID               string              `json:"-"`
		Name             string              `json:"name"`
		Description      string              `json:"description"`
		TimeoutSeconds   int                 `json:"timeout_seconds"`
		PythonScriptFile string              `json:"python_script_file"`
		Data             map[string]any      `json:"data,omitempty"`
		Scoring          *CheckScoringConfig `json:"scoring,omitempty"`
	}

	TeamConfig struct {
		ID          string         `json:"-"`
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Groups      []string       `json:"groups"`
		Data        map[string]any `json:"data,omitempty"`
	}

	Config struct {
		WebServer struct {
			BindAddress    string `json:"bind_address" default:"[::]:8443" validate:"required"`
			AllowedOrigins string `json:"allowed_origins" default:"http://localhost:5500,http://127.0.0.1:5500,http://[::1]:5500"`
			TLS_Directory  string `json:"tls_directory" default:""`
		} `json:"web_server"`
		Database struct {
			FilePath          string `json:"file_path" default:"./tallyscore.db" validate:"required"`
			MaxHistoryMinutes int    `json:"max_history_minutes" default:"0"`
		} `json:"database"`
		Checks ChecksConfig           `json:"checks"`
		Teams  map[string]*TeamConfig `json:"teams"`
	}
)

const (
	GroupScheduleKindCron   GroupScheduleKind = "cron"
	GroupScheduleKindWindow GroupScheduleKind = "window"

	SchedulingMergeStrategyNever  SchedulingMergeStrategy = "never"
	SchedulingMergeStrategyTeam   SchedulingMergeStrategy = "team"
	SchedulingMergeStrategyAlways SchedulingMergeStrategy = "always"
)

var Conf Config

// Init loads configuration from config.json.
func Init(path string) (err error) {
	if Conf, err = goconf.LoadConfig[Config](path, goconf.WithIndentSpaces(4), goconf.WithNewFileBehavior(goconf.NewFileBehaviorCreateAndTry), goconf.WithFormat(goconf.FormatJSON)); err != nil {
		err = fmt.Errorf("failed to load config: %w", err)
	}

	return
}
