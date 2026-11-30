package db

import "time"

type (
	CheckResult struct {
		ID        int       `gosqlite:"id,primary,increment"`
		TeamID    string    `gosqlite:"team_id"`
		CheckID   string    `gosqlite:"check_id"`
		Timestamp time.Time `gosqlite:"timestamp"`
		Result    string    `gosqlite:"result"`
		Message   string    `gosqlite:"message"`
		Details   string    `gosqlite:"details"`
		Score     float64   `gosqlite:"score"`
	}

	Team struct {
		ID          string  `gosqlite:"id,primary,unique" json:"id"`
		Name        string  `gosqlite:"name,unique" json:"name"`
		Description string  `gosqlite:"description" json:"description"`
		Score       float64 `gosqlite:"score" json:"score"`
	}

	Inject struct {
		ID               string `gosqlite:"id,primary,unique"`
		Name             string `gosqlite:"name"`
		Description      string `gosqlite:"description"`
		Kind             string `gosqlite:"kind"`
		Instructions     string `gosqlite:"instructions"`
		AvailabilityFrom string `gosqlite:"availability_from"`
		AvailabilityDue  string `gosqlite:"availability_due"`
		Configuration    string `gosqlite:"configuration"`
	}

	TeamInject struct {
		ID        string    `gosqlite:"id,primary,unique"`
		TeamID    string    `gosqlite:"team_id"`
		InjectID  string    `gosqlite:"inject_id"`
		StartedAt time.Time `gosqlite:"started_at"`
	}

	User struct {
		Username     string `gosqlite:"username,primary,unique"`
		FullName     string `gosqlite:"full_name"`
		PasswordHash string `gosqlite:"password_hash"`
		Grader       bool   `gosqlite:"grader"`
		Disabled     bool   `gosqlite:"disabled"`
		Teams        string `gosqlite:"teams"`
	}

	InjectSubmission struct {
		ID          string    `gosqlite:"id,primary,unique"`
		TeamID      string    `gosqlite:"team_id"`
		InjectID    string    `gosqlite:"inject_id"`
		SubmittedBy string    `gosqlite:"submitted_by"`
		SubmittedAt time.Time `gosqlite:"submitted_at"`
		Response    string    `gosqlite:"response"`
		FileName    string    `gosqlite:"file_name"`
		FilePath    string    `gosqlite:"file_path"`
		Score       float64   `gosqlite:"score"`
		Graded      bool      `gosqlite:"graded"`
		Published   bool      `gosqlite:"published"`
		Feedback    string    `gosqlite:"feedback"`
		GradedBy    string    `gosqlite:"graded_by"`
		GradedAt    time.Time `gosqlite:"graded_at"`
	}
)
