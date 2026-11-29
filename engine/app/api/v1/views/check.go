package views

import "github.com/z46-dev/tallyscore/engine/config"

type Check struct {
	ID             string                     `json:"id"`
	Name           string                     `json:"name"`
	Description    string                     `json:"description"`
	TimeoutSeconds int                        `json:"timeout_seconds"`
	Scoring        *config.CheckScoringConfig `json:"scoring,omitempty"`
}

// CheckView returns public check metadata without its script path or configured data.
func CheckView(check *config.CheckConfig, id string) (view Check) {
	view = Check{
		ID:             id,
		Name:           check.Name,
		Description:    check.Description,
		TimeoutSeconds: check.TimeoutSeconds,
		Scoring:        check.Scoring,
	}

	return
}
