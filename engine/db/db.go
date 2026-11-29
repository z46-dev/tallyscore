package db

import (
	"fmt"
	"sync"

	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tallyscore/engine/config"
)

var (
	Driver       *gosqlite.Driver
	CheckResults *gosqlite.RegisteredStruct[CheckResult]
	Teams        *gosqlite.RegisteredStruct[Team]
	opts         gosqlite.MigrationOptions = gosqlite.MigrationOptions{
		AllowDestructive: false,
	}
	scoreLock sync.Mutex
)

// Init opens the database and migrates its registered tables.
func Init() (err error) {
	if Driver, err = gosqlite.Begin(config.Conf.Database.FilePath); err != nil {
		return
	}

	if CheckResults, err = registerAndMigrate[CheckResult](opts); err != nil {
		return
	}

	if Teams, err = registerAndMigrate[Team](opts); err != nil {
		return
	}

	return
}

// SyncTeams creates configured teams and restores cached score totals from result events.
func SyncTeams() (err error) {
	for teamID, teamConfig := range config.Conf.Teams {
		if teamConfig == nil {
			err = fmt.Errorf("team %s has no configuration", teamID)
			return
		}

		var team *Team
		if team, err = Teams.Select(teamID); err != nil {
			return
		}

		if team == nil {
			team = &Team{ID: teamID, Name: teamConfig.Name, Description: teamConfig.Description}
			if err = Teams.Insert(team); err != nil {
				return
			}
			continue
		}

		team.Name = teamConfig.Name
		team.Description = teamConfig.Description
		if err = Teams.Update(team); err != nil {
			return
		}
	}

	return rebuildTeamScores()
}

// RecordCheckResult inserts a result event and adds its awarded points to the team score.
func RecordCheckResult(event CheckResult) (err error) {
	scoreLock.Lock()
	defer scoreLock.Unlock()

	var team *Team
	if team, err = Teams.Select(event.TeamID); err != nil {
		return
	} else if team == nil {
		err = fmt.Errorf("team %s does not exist", event.TeamID)
		return
	}

	if err = CheckResults.Insert(&event); err != nil {
		return
	}

	team.Score += event.Score
	if err = Teams.Update(team); err != nil {
		if deleteErr := CheckResults.Delete(event.ID); deleteErr != nil {
			err = fmt.Errorf("team score update failed: %v; result rollback failed: %w", err, deleteErr)
		}

		return
	}

	return
}

// rebuildTeamScores restores cumulative team totals from result events.
func rebuildTeamScores() (err error) {
	var (
		events []*CheckResult
		teams  []*Team
		scores map[string]float64 = make(map[string]float64)
	)

	if events, err = CheckResults.SelectAll(); err != nil {
		return
	}

	for _, event := range events {
		scores[event.TeamID] += event.Score
	}

	if teams, err = Teams.SelectAll(); err != nil {
		return
	}

	for _, team := range teams {
		if team.Score != scores[team.ID] {
			team.Score = scores[team.ID]
			if err = Teams.Update(team); err != nil {
				return
			}
		}
	}

	return
}

// registerAndMigrate registers a database type and applies its migrations.
func registerAndMigrate[T any](opts gosqlite.MigrationOptions) (registered *gosqlite.RegisteredStruct[T], err error) {
	if registered, err = gosqlite.Register(Driver, *new(T)); err != nil {
		err = fmt.Errorf("failed to register struct: %w", err)
		return
	}

	var migrationReport *gosqlite.MigrationReport
	if migrationReport, err = registered.Migrate(opts); err != nil {
		err = fmt.Errorf("failed to migrate struct: %w", err)
		return
	}

	if migrationReport != nil && migrationReport.Rebuilt {
		fmt.Printf("Migration report indicates that the struct was rebuilt: %+v\n", migrationReport)
	}

	return
}
