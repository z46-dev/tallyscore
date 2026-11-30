package db

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/z46-dev/gosqlite"
	"github.com/z46-dev/tallyscore/engine/config"
	"golang.org/x/crypto/bcrypt"
)

var (
	Driver            *gosqlite.Driver
	CheckResults      *gosqlite.RegisteredStruct[CheckResult]
	Teams             *gosqlite.RegisteredStruct[Team]
	Injects           *gosqlite.RegisteredStruct[Inject]
	TeamInjects       *gosqlite.RegisteredStruct[TeamInject]
	Users             *gosqlite.RegisteredStruct[User]
	InjectSubmissions *gosqlite.RegisteredStruct[InjectSubmission]
	opts              gosqlite.MigrationOptions = gosqlite.MigrationOptions{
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

	if Users, err = registerAndMigrate[User](opts); err != nil {
		return
	}

	if InjectSubmissions, err = registerAndMigrate[InjectSubmission](opts); err != nil {
		return
	}

	return
}

// SyncUsers imports configured default users and applies their role and team assignments.
func SyncUsers() (err error) {
	for username, userConfig := range config.Conf.Users {
		if userConfig == nil {
			err = fmt.Errorf("user %s has no configuration", username)
			return
		}

		var user *User
		if user, err = Users.Select(username); err != nil {
			return
		}

		if user != nil {
			continue
		}

		if userConfig.Password == "" {
			err = fmt.Errorf("configured user %s has an empty password", username)
			return
		}

		var assignedTeams map[string]bool = make(map[string]bool)
		for _, teamID := range userConfig.Teams {
			if assignedTeams[teamID] {
				err = fmt.Errorf("user %s is assigned to team %s more than once", username, teamID)
				return
			}

			assignedTeams[teamID] = true
			if config.Conf.Teams[teamID] == nil {
				err = fmt.Errorf("user %s references unknown team %s", username, teamID)
				return
			}
		}

		var passwordHash []byte
		if passwordHash, err = bcrypt.GenerateFromPassword([]byte(userConfig.Password), bcrypt.DefaultCost); err != nil {
			return
		}

		user = &User{Username: username, FullName: userConfig.FullName, PasswordHash: string(passwordHash), Grader: userConfig.Grader}
		var teams []byte
		if teams, err = json.Marshal(userConfig.Teams); err != nil {
			return
		}

		user.Teams = string(teams)
		if err = Users.Insert(user); err != nil {
			return
		}
	}

	return
}

// AddUser creates a user with a bcrypt password hash.
func AddUser(username, fullName, password string) (err error) {
	if username == "" || password == "" {
		err = fmt.Errorf("username and password are required")
		return
	}

	var user *User
	if user, err = Users.Select(username); err != nil {
		return
	} else if user != nil && !user.Disabled {
		err = fmt.Errorf("user %s already exists", username)
		return
	}

	var passwordHash []byte
	if passwordHash, err = bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost); err != nil {
		return
	}

	if fullName == "" {
		fullName = username
	}

	var insert bool = user == nil
	if user == nil {
		user = &User{Username: username}
	}

	user.FullName = fullName
	user.PasswordHash = string(passwordHash)
	user.Teams = "[]"
	user.Grader = false
	user.Disabled = false
	if insert {
		err = Users.Insert(user)
	} else {
		err = Users.Update(user)
	}

	return
}

// AuthenticateUser validates a username and password using the stored bcrypt hash.
func AuthenticateUser(username, password string) (user *User, err error) {
	if user, err = Users.Select(username); err != nil {
		return
	}

	if user == nil || user.Disabled || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		user = nil
	}

	return
}

// UserHasTeam reports whether a user is assigned to a team.
func UserHasTeam(user *User, teamID string) (hasTeam bool) {
	var teams []string
	if json.Unmarshal([]byte(user.Teams), &teams) == nil {
		hasTeam = slices.Contains(teams, teamID)
	}

	return
}

// StartInject records the first time a team opens a timed inject.
func StartInject(teamID, injectID string) (assignment *TeamInject, err error) {
	var (
		changed bool
	)
	if assignment, err = TeamInjects.Select(teamID + "/" + injectID); err != nil {
		return
	} else if assignment == nil {
		err = fmt.Errorf("inject %s is not assigned to team %s", injectID, teamID)
		return
	}

	if assignment.AttemptNumber == 0 {
		assignment.AttemptNumber = 1
		changed = true
		var submission *InjectSubmission
		if submission, err = InjectSubmissions.Select(teamID + "/" + injectID); err != nil {
			return
		} else if submission != nil && !submission.SubmittedAt.IsZero() && submission.AttemptNumber == 0 {
			submission.AttemptNumber = 1
			if err = InjectSubmissions.Update(submission); err != nil {
				return
			}
		}
	}
	if assignment.StartedAt.IsZero() {
		assignment.StartedAt = time.Now().UTC()
		changed = true
	}
	if changed {
		if err = TeamInjects.Update(assignment); err != nil {
			return
		}
	}

	return
}

// StartNewInjectAttempt advances an assignment and resets its timed attempt start.
func StartNewInjectAttempt(teamID, injectID string) (assignment *TeamInject, err error) {
	scoreLock.Lock()
	defer scoreLock.Unlock()

	if assignment, err = TeamInjects.Select(teamID + "/" + injectID); err != nil {
		return
	} else if assignment == nil {
		err = fmt.Errorf("inject %s is not assigned to team %s", injectID, teamID)
		return
	}

	assignment.AttemptNumber++
	assignment.StartedAt = time.Now().UTC()
	if err = TeamInjects.Update(assignment); err != nil {
		return
	}

	return
}

// SetUserTeam changes one user's assignment to a team.
func SetUserTeam(username, teamID string, add bool) (err error) {
	if team, selectErr := Teams.Select(teamID); selectErr != nil {
		err = selectErr
		return
	} else if team == nil {
		err = fmt.Errorf("team %s does not exist", teamID)
		return
	}

	var user *User
	if user, err = Users.Select(username); err != nil {
		return
	} else if user == nil || user.Disabled {
		err = fmt.Errorf("user %s does not exist", username)
		return
	}

	var teams []string
	if err = json.Unmarshal([]byte(user.Teams), &teams); err != nil {
		return
	}

	if add && !slices.Contains(teams, teamID) {
		teams = append(teams, teamID)
	} else if !add {
		teams = slices.DeleteFunc(teams, func(current string) bool { return current == teamID })
	}

	var updated []byte
	if updated, err = json.Marshal(teams); err != nil {
		return
	}

	user.Teams = string(updated)
	err = Users.Update(user)
	return
}

// SetUserGrader changes whether a user can grade inject submissions.
func SetUserGrader(username string, grader bool) (err error) {
	var user *User
	if user, err = Users.Select(username); err != nil {
		return
	} else if user == nil || user.Disabled {
		err = fmt.Errorf("user %s does not exist", username)
		return
	}

	user.Grader = grader
	err = Users.Update(user)
	return
}

// ResetUserPassword replaces a user's password with a new bcrypt hash.
func ResetUserPassword(username, password string) (err error) {
	if password == "" {
		err = fmt.Errorf("password is required")
		return
	}

	var user *User
	if user, err = Users.Select(username); err != nil {
		return
	} else if user == nil || user.Disabled {
		err = fmt.Errorf("user %s does not exist", username)
		return
	}

	var passwordHash []byte
	if passwordHash, err = bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost); err != nil {
		return
	}

	user.PasswordHash = string(passwordHash)
	err = Users.Update(user)
	return
}

// RemoveUser deletes a user account.
func RemoveUser(username string) (err error) {
	var user *User
	if user, err = Users.Select(username); err != nil {
		return
	} else if user == nil || user.Disabled {
		err = fmt.Errorf("user %s does not exist", username)
		return
	}

	user.Disabled = true
	user.PasswordHash = ""
	user.Grader = false
	user.Teams = "[]"
	err = Users.Update(user)
	return
}

// SaveInjectSubmission creates or replaces a team's inject submission.
func SaveInjectSubmission(submission *InjectSubmission) (err error) {
	scoreLock.Lock()
	defer scoreLock.Unlock()

	var existing *InjectSubmission
	if existing, err = InjectSubmissions.Select(submission.ID); err != nil {
		return
	}

	if existing == nil {
		err = InjectSubmissions.Insert(submission)
		return
	}

	var team *Team
	if team, err = Teams.Select(existing.TeamID); err != nil {
		return
	} else if team == nil {
		err = fmt.Errorf("team %s does not exist", existing.TeamID)
		return
	}

	var old InjectSubmission = *existing
	if existing.Published {
		team.Score -= existing.Score
	}

	if err = InjectSubmissions.Update(submission); err != nil {
		return
	}

	if err = Teams.Update(team); err != nil {
		if rollbackErr := InjectSubmissions.Update(&old); rollbackErr != nil {
			err = fmt.Errorf("team score update failed: %v; submission rollback failed: %w", err, rollbackErr)
		}

		return
	}

	return
}

// PostInjectGrade saves a grade and publishes it to the team's cumulative score when requested.
func PostInjectGrade(submission *InjectSubmission, score float64, feedback, grader string, publish bool) (err error) {
	scoreLock.Lock()
	defer scoreLock.Unlock()

	var (
		team *Team
		old  InjectSubmission = *submission
	)

	if team, err = Teams.Select(submission.TeamID); err != nil {
		return
	} else if team == nil {
		err = fmt.Errorf("team %s does not exist", submission.TeamID)
		return
	}

	var delta float64 = 0
	if submission.Published {
		delta -= submission.Score
	}

	submission.Score = score
	submission.Feedback = feedback
	submission.GradedBy = grader
	submission.GradedAt = time.Now().UTC()
	submission.Graded = true
	submission.Published = publish
	if publish {
		delta += score
	}

	team.Score += delta
	if err = InjectSubmissions.Update(submission); err != nil {
		return
	}

	if err = Teams.Update(team); err != nil {
		if rollbackErr := InjectSubmissions.Update(&old); rollbackErr != nil {
			err = fmt.Errorf("team score update failed: %v; submission rollback failed: %w", err, rollbackErr)
		}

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
		events      []*CheckResult
		submissions []*InjectSubmission
		teams       []*Team
		scores      map[string]float64 = make(map[string]float64)
	)

	if events, err = CheckResults.SelectAll(); err != nil {
		return
	}

	for _, event := range events {
		scores[event.TeamID] += event.Score
	}

	if submissions, err = InjectSubmissions.SelectAll(); err != nil {
		return
	}

	for _, submission := range submissions {
		if submission.Published {
			scores[submission.TeamID] += submission.Score
		}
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
