package db

import (
	"fmt"
	"time"

	"github.com/z46-dev/gosqlite"
)

// CheckResultsSince returns one team's check events at or after the given timestamp.
func CheckResultsSince(teamID string, since time.Time) (events []*CheckResult, err error) {
	var teamField, timestampField *gosqlite.RegisteredStructField
	for index := range CheckResults.Fields {
		var field *gosqlite.RegisteredStructField = &CheckResults.Fields[index]
		switch field.RealName {
		case "TeamID":
			teamField = field
		case "Timestamp":
			timestampField = field
		}
	}

	if teamField == nil || timestampField == nil {
		err = fmt.Errorf("check result team or timestamp field is not registered")
		return
	}

	var filter *gosqlite.Filter = gosqlite.NewFilter().KeyCmp(teamField, gosqlite.OpEqual, teamID).And().KeyCmp(timestampField, gosqlite.OpGreaterThanOrEqual, since)
	filter.Ordering(timestampField, false)
	events, err = CheckResults.SelectAllWithFilter(filter)
	return
}
