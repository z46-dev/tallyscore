package db

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tallyscore/engine/config"
)

var (
	Driver       *gosqlite.Driver
	CheckResults *gosqlite.RegisteredStruct[CheckResult]
	Teams        *gosqlite.RegisteredStruct[Team]
	Injects      *gosqlite.RegisteredStruct[Inject]
	TeamInjects  *gosqlite.RegisteredStruct[TeamInject]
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

	if Injects, err = registerAndMigrate[Inject](opts); err != nil {
		return
	}

	if TeamInjects, err = registerAndMigrate[TeamInject](opts); err != nil {
		return
	}

	return
}

// SyncInjects stores configured inject definitions and team assignments.
func SyncInjects() (err error) {
	var configuredAssignments map[string]bool = make(map[string]bool)
	for injectID, injectConfig := range config.Conf.Injects {
		if injectConfig == nil {
			err = fmt.Errorf("inject %s has no configuration", injectID)
			return
		}

		var (
			kind string
			data []byte
		)

		switch {
		case injectConfig.Quiz != nil:
			kind = "quiz"
		case injectConfig.DocumentUpload != nil:
			kind = "document_upload"
		case injectConfig.ExternalGrading != nil:
			kind = "external_grading"
		}

		if data, err = json.Marshal(injectConfig); err != nil {
			return
		}

		var instructions []byte
		if instructions, err = json.Marshal(injectConfig.Instructions); err != nil {
			return
		}

		var (
			row    *Inject
			insert bool
		)

		if row, err = Injects.Select(injectID); err != nil {
			return
		}

		if row == nil {
			row = &Inject{ID: injectID}
			insert = true
		}

		row.Name = injectConfig.Name
		row.Description = injectConfig.Description
		row.Kind = kind
		row.Instructions = string(instructions)
		row.Configuration = string(data)
		if injectConfig.Availability != nil {
			row.AvailabilityFrom = injectConfig.Availability.From
			row.AvailabilityDue = injectConfig.Availability.Due
		}

		if insert {
			if err = Injects.Insert(row); err != nil {
				return
			}
		} else if err = Injects.Update(row); err != nil {
			return
		}
	}

	for teamID, teamConfig := range config.Conf.Teams {
		if teamConfig == nil {
			err = fmt.Errorf("team %s has no configuration", teamID)
			return
		}

		for _, injectID := range teamConfig.Injects {
			var assignmentID string = teamID + "/" + injectID
			configuredAssignments[assignmentID] = true

			var assignment *TeamInject
			if assignment, err = TeamInjects.Select(assignmentID); err != nil {
				return
			}

			if assignment != nil {
				continue
			}

			assignment = &TeamInject{ID: assignmentID, TeamID: teamID, InjectID: injectID}
			if err = TeamInjects.Insert(assignment); err != nil {
				return
			}
		}
	}

	var assignments []*TeamInject
	if assignments, err = TeamInjects.SelectAll(); err != nil {
		return
	}

	for _, assignment := range assignments {
		if !configuredAssignments[assignment.ID] {
			if err = TeamInjects.Delete(assignment.ID); err != nil {
				return
			}
		}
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
