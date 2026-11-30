package config

import (
	"fmt"
	"time"

	"github.com/z46-dev/goconf"
)

type SchedulingMergeStrategy string

type (
	GroupScheduleKind string

	ChecksConfig struct {
		PythonScriptDirectory   string                  `json:"python_script_directory"`
		SchedulingMergeStrategy SchedulingMergeStrategy `json:"scheduling_merge_strategy" default:"never"`
		Calendar                []CalendarEventConfig   `json:"calendar,omitempty"`
		Groups                  map[string]*GroupConfig `json:"groups"`
	}

	CalendarEventKind string

	CalendarEventConfig struct {
		Datetime string            `json:"datetime"`
		Event    CalendarEventKind `json:"event"`
		At       time.Time         `json:"-"`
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

	InjectConfig struct {
		ID                    string                    `json:"-"`
		Name                  string                    `json:"name"`
		Description           string                    `json:"description"`
		AllowMultipleAttempts bool                      `json:"allow_multiple_attempts"`
		Instructions          *InjectInstructionsConfig `json:"instructions"`
		Availability          *InjectAvailabilityConfig `json:"availability"`
		Quiz                  *QuizConfig               `json:"quiz,omitempty"`
		DocumentUpload        *DocumentUploadConfig     `json:"document_upload,omitempty"`
		ExternalGrading       *ExternalGradingConfig    `json:"external_grading,omitempty"`
	}

	InjectInstructionsConfig struct {
		Text         string `json:"text,omitempty"`
		DocumentFile string `json:"document_file,omitempty"`
	}

	InjectAvailabilityConfig struct {
		From string `json:"from"`
		Due  string `json:"due"`
	}

	QuizConfig struct {
		TimeLimitSeconds int                  `json:"time_limit_seconds"`
		ShuffleQuestions bool                 `json:"shuffle_questions"`
		Questions        []QuizQuestionConfig `json:"questions"`
	}

	QuizQuestionConfig struct {
		Question       string                `json:"question"`
		MultipleChoice *MultipleChoiceConfig `json:"multiple_choice,omitempty"`
		MultipleSelect *MultipleSelectConfig `json:"multiple_select,omitempty"`
		TextInput      *TextInputConfig      `json:"text_input,omitempty"`
		Matching       *MatchingConfig       `json:"matching,omitempty"`
		Ordering       *OrderingConfig       `json:"ordering,omitempty"`
		TrueFalse      *TrueFalseConfig      `json:"true_false,omitempty"`
		NumberInput    *NumberInputConfig    `json:"number_input,omitempty"`
	}

	QuizChoiceConfig struct {
		Text      string `json:"text"`
		IsCorrect bool   `json:"is_correct"`
	}

	MultipleChoiceConfig struct {
		Points         float64            `json:"points"`
		ShuffleChoices bool               `json:"shuffle_choices"`
		Choices        []QuizChoiceConfig `json:"choices"`
	}

	MultipleSelectConfig struct {
		PointsForCorrect         float64            `json:"points_for_correct"`
		PointsForIncorrect       float64            `json:"points_for_incorrect"`
		MinimumPointsForQuestion float64            `json:"minimum_points_for_question"`
		ShuffleChoices           bool               `json:"shuffle_choices"`
		Choices                  []QuizChoiceConfig `json:"choices"`
	}

	TextInputConfig struct {
		Points float64 `json:"points"`
		Kind   string  `json:"kind"`
	}

	MatchingPairConfig struct {
		Left  string `json:"left"`
		Right string `json:"right"`
	}

	MatchingConfig struct {
		PointsForCorrect         float64              `json:"points_for_correct"`
		PointsForIncorrect       float64              `json:"points_for_incorrect"`
		MinimumPointsForQuestion float64              `json:"minimum_points_for_question"`
		ShuffleLeftSide          bool                 `json:"shuffle_left_side"`
		Pairs                    []MatchingPairConfig `json:"pairs"`
	}

	OrderingItemConfig struct {
		Text string `json:"text"`
	}

	OrderingConfig struct {
		PointsForCorrect         float64              `json:"points_for_correct"`
		PointsForIncorrect       float64              `json:"points_for_incorrect"`
		MinimumPointsForQuestion float64              `json:"minimum_points_for_question"`
		Items                    []OrderingItemConfig `json:"items"`
	}

	TrueFalseConfig struct {
		Points        float64 `json:"points"`
		CorrectAnswer bool    `json:"correct_answer"`
	}

	MarginOfErrorConfig struct {
		Above float64 `json:"above"`
		Below float64 `json:"below"`
	}

	NumberInputConfig struct {
		Points         float64              `json:"points"`
		Kind           string               `json:"kind"`
		MarginOfError  *MarginOfErrorConfig `json:"margin_of_error,omitempty"`
		CorrectAnswers []float64            `json:"correct_answers"`
	}

	DocumentUploadConfig struct {
		Points           float64  `json:"points"`
		AllowedFileTypes []string `json:"allowed_file_types"`
		MaxFileSizeBytes int64    `json:"max_file_size_bytes"`
	}

	ExternalGradingConfig struct {
		Points float64 `json:"points"`
	}

	TeamConfig struct {
		ID          string         `json:"-"`
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Groups      []string       `json:"groups"`
		Injects     []string       `json:"injects,omitempty"`
		Data        map[string]any `json:"data,omitempty"`
	}

	UserConfig struct {
		Username string   `json:"-"`
		FullName string   `json:"full_name"`
		Password string   `json:"password"`
		Grader   bool     `json:"grader"`
		Teams    []string `json:"teams"`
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
		Checks  ChecksConfig             `json:"checks"`
		Injects map[string]*InjectConfig `json:"injects,omitempty"`
		Teams   map[string]*TeamConfig   `json:"teams"`
		Users   map[string]*UserConfig   `json:"users,omitempty"`
	}
)

const (
	GroupScheduleKindCron   GroupScheduleKind = "cron"
	GroupScheduleKindWindow GroupScheduleKind = "window"
	CalendarEventStart      CalendarEventKind = "start"
	CalendarEventEnd        CalendarEventKind = "end"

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
