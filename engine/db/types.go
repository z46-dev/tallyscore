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
		ID          string  `gosqlite:"id,primary,unique"`
		Name        string  `gosqlite:"name,unique"`
		Description string  `gosqlite:"description"`
		Score       float64 `gosqlite:"score"`
	}
)
