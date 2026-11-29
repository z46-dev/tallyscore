package db

import "time"

type (
	Result uint8

	CheckResult struct {
		ID        string    `gosqlite:"id,primary,unique"`
		Timestamp time.Time `gosqlite:"timestamp"`
		Result    Result    `gosqlite:"result"`
	}
)

const (
	ResultPass Result = iota
	ResultWarn
	ResultFail
	ResultError
	ResultTimeout
)
