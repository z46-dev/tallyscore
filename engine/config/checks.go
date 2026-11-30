package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"strings"
	"time"
)

// Expects Conf to be loaded first
func InitAndValidateChecksConfig() (err error) {
	// Validate
	switch Conf.Checks.SchedulingMergeStrategy {
	case "":
		Conf.Checks.SchedulingMergeStrategy = SchedulingMergeStrategyNever
	case SchedulingMergeStrategyNever, SchedulingMergeStrategyTeam, SchedulingMergeStrategyAlways:
	default:
		return fmt.Errorf("invalid scheduling_merge_strategy %q", Conf.Checks.SchedulingMergeStrategy)
	}

	if err = validateCalendar(Conf.Checks.Calendar); err != nil {
		return
	}

	// Ensure that for any given group it has at least one check and or at least one subgroup
	// Map merging is shallow
	var dive func(group *GroupConfig, data map[string]any) (errs []error)
	dive = func(group *GroupConfig, data map[string]any) (errs []error) {
		if group == nil {
			errs = append(errs, errors.New("group configuration cannot be null"))
			return
		}

		if group.ID == "" || strings.Contains(group.ID, "/") {
			errs = append(errs, errors.New("group ID must be non-empty and cannot contain '/'"))
		}

		if group.Data == nil {
			group.Data = make(map[string]any)
		}

		if data == nil {
			data = make(map[string]any)
		}

		var newData map[string]any = maps.Clone(data)
		maps.Copy(newData, group.Data)
		group.Data = newData

		if len(group.Checks) == 0 && len(group.Groups) == 0 {
			errs = append(errs, errors.New("group "+group.ID+" has no checks or subgroups"))
		}

		for subgroupID, subgroup := range group.Groups {
			if subgroup == nil {
				errs = append(errs, errors.New("group "+group.ID+" has a null subgroup "+subgroupID))
				continue
			}

			subgroup.ID = subgroupID
			if group.Schedule != nil && subgroup.Schedule == nil {
				subgroup.Schedule = group.Schedule
			}

			errs = append(errs, dive(subgroup, group.Data)...)
		}

		if len(group.Checks) > 0 && group.Schedule == nil {
			errs = append(errs, errors.New("group "+group.ID+" has checks but has no schedule and does not inherit a schedule"))
		}

		for checkID, check := range group.Checks {
			if check == nil {
				errs = append(errs, errors.New("group "+group.ID+" has a null check "+checkID))
				continue
			}

			check.ID = checkID
			if check.ID == "" || strings.Contains(check.ID, "/") {
				errs = append(errs, errors.New("check ID must be non-empty and cannot contain '/'"))
			}

			if check.TimeoutSeconds <= 0 {
				errs = append(errs, errors.New("check "+check.ID+" has invalid timeout_seconds"))
			}

			if check.Data == nil {
				check.Data = make(map[string]any)
			}

			var newData map[string]any = maps.Clone(group.Data)
			maps.Copy(newData, check.Data)
			check.Data = newData

			var (
				scriptFileInfo os.FileInfo
				scriptFilePath string = path.Join(Conf.Checks.PythonScriptDirectory, check.PythonScriptFile)
			)

			if scriptFileInfo, err = os.Stat(scriptFilePath); err != nil {
				errs = append(errs, errors.New("check "+check.ID+" has invalid python_script_file: "+scriptFilePath))
			} else if scriptFileInfo.IsDir() {
				errs = append(errs, errors.New("check "+check.ID+" has invalid python_script_file: "+scriptFilePath+" is a directory"))
			}
		}

		return
	}

	var allErrs []error
	if len(Conf.Teams) == 0 {
		allErrs = append(allErrs, errors.New("configuration has no teams"))
	}

	for groupID, group := range Conf.Checks.Groups {
		if group == nil {
			allErrs = append(allErrs, errors.New("group "+groupID+" has null configuration"))
			continue
		}

		group.ID = groupID

		if group.Data == nil {
			group.Data = make(map[string]any)
		}

		allErrs = append(allErrs, dive(group, nil)...)
	}

	for teamID, team := range Conf.Teams {
		if team == nil {
			allErrs = append(allErrs, errors.New("team "+teamID+" has null configuration"))
			continue
		}

		team.ID = teamID
		var selectedInjects map[string]bool = make(map[string]bool)
		for _, injectID := range team.Injects {
			if selectedInjects[injectID] {
				allErrs = append(allErrs, errors.New("team "+team.ID+" selects inject "+injectID+" more than once"))
			}

			selectedInjects[injectID] = true
			if _, ok := Conf.Injects[injectID]; !ok {
				allErrs = append(allErrs, errors.New("team "+team.ID+" references unknown inject "+injectID))
			}
		}

		if team.ID == "" || strings.Contains(team.ID, "/") {
			allErrs = append(allErrs, errors.New("team ID must be non-empty and cannot contain '/'"))
		}

		if len(team.Groups) == 0 {
			allErrs = append(allErrs, errors.New("team "+team.ID+" has no groups"))
		}

		var selectedGroups map[string]bool = make(map[string]bool)
		for _, groupID := range team.Groups {
			if selectedGroups[groupID] {
				allErrs = append(allErrs, errors.New("team "+team.ID+" selects group "+groupID+" more than once"))
			}

			selectedGroups[groupID] = true
			if _, ok := Conf.Checks.Groups[groupID]; !ok {
				allErrs = append(allErrs, errors.New("team "+team.ID+" references unknown group "+groupID))
			}
		}
	}

	for injectID, inject := range Conf.Injects {
		if inject == nil {
			allErrs = append(allErrs, errors.New("inject "+injectID+" has null configuration"))
			continue
		}

		inject.ID = injectID
		if injectID == "" || strings.Contains(injectID, "/") {
			allErrs = append(allErrs, errors.New("inject ID must be non-empty and cannot contain '/'"))
		}

		if inject.Availability == nil {
			allErrs = append(allErrs, errors.New("inject "+injectID+" has no availability"))
		} else {
			var from, due time.Time
			if from, err = time.Parse(time.RFC3339Nano, inject.Availability.From); err != nil {
				allErrs = append(allErrs, fmt.Errorf("inject %s has invalid availability.from: %w", injectID, err))
			}

			if due, err = time.Parse(time.RFC3339Nano, inject.Availability.Due); err != nil {
				allErrs = append(allErrs, fmt.Errorf("inject %s has invalid availability.due: %w", injectID, err))
			} else if !from.IsZero() && !due.After(from) {
				allErrs = append(allErrs, errors.New("inject "+injectID+" availability.due must be after availability.from"))
			}
		}

		var kinds int
		if inject.Quiz != nil {
			kinds++
			if len(inject.Quiz.Questions) == 0 {
				allErrs = append(allErrs, errors.New("inject "+injectID+" quiz has no questions"))
			}

			if inject.Quiz.TimeLimitSeconds < 0 {
				allErrs = append(allErrs, errors.New("inject "+injectID+" quiz has invalid time_limit_seconds"))
			}

			for questionIndex, question := range inject.Quiz.Questions {
				var questionKinds int
				if question.MultipleChoice != nil {
					questionKinds++
				}

				if question.MultipleSelect != nil {
					questionKinds++
				}

				if question.TextInput != nil {
					questionKinds++
				}

				if question.Matching != nil {
					questionKinds++
				}

				if question.Ordering != nil {
					questionKinds++
					if len(question.Ordering.Items) < 2 {
						allErrs = append(allErrs, fmt.Errorf("inject %s quiz question %d ordering needs at least two items", injectID, questionIndex))
					}
				}

				if question.TrueFalse != nil {
					questionKinds++
				}

				if question.NumberInput != nil {
					questionKinds++
				}

				if questionKinds != 1 {
					allErrs = append(allErrs, fmt.Errorf("inject %s quiz question %d must define exactly one question type", injectID, questionIndex))
				}
			}
		}

		if inject.DocumentUpload != nil {
			kinds++
			if inject.DocumentUpload.MaxFileSizeBytes <= 0 || len(inject.DocumentUpload.AllowedFileTypes) == 0 {
				allErrs = append(allErrs, errors.New("inject "+injectID+" document_upload needs allowed_file_types and positive max_file_size_bytes"))
			}
		}

		if inject.ExternalGrading != nil {
			kinds++
		}

		if kinds != 1 {
			allErrs = append(allErrs, errors.New("inject "+injectID+" must define exactly one inject type"))
		}
	}

	for username, user := range Conf.Users {
		if user == nil {
			allErrs = append(allErrs, errors.New("user "+username+" has null configuration"))
			continue
		}

		if username == "" {
			allErrs = append(allErrs, errors.New("user username cannot be empty"))
		}

		user.Username = username
		if user.Password == "" {
			allErrs = append(allErrs, errors.New("user "+username+" has an empty password"))
		}

		var selectedUserTeams map[string]bool = make(map[string]bool)
		for _, teamID := range user.Teams {
			if selectedUserTeams[teamID] {
				allErrs = append(allErrs, errors.New("user "+username+" selects team "+teamID+" more than once"))
			}

			selectedUserTeams[teamID] = true
			if Conf.Teams[teamID] == nil {
				allErrs = append(allErrs, errors.New("user "+username+" references unknown team "+teamID))
			}
		}
	}

	if len(allErrs) > 0 {
		err = fmt.Errorf("checks config validation failed with %d errors: %v", len(allErrs), errors.Join(allErrs...))
	}

	return
}

// validateCalendar parses and validates ordered global check enable/disable events.
func validateCalendar(calendar []CalendarEventConfig) (err error) {
	var (
		active bool
		last   time.Time
	)

	for index := range calendar {
		event := &calendar[index]
		switch event.Event {
		case CalendarEventStart:
			if active {
				return fmt.Errorf("checks calendar event %d starts while checks are already enabled", index)
			}

			active = true
		case CalendarEventEnd:
			if !active {
				return fmt.Errorf("checks calendar event %d ends while checks are disabled", index)
			}

			active = false
		default:
			return fmt.Errorf("checks calendar event %d has invalid event %q", index, event.Event)
		}

		if event.Datetime == "" {
			if index != 0 || event.Event != CalendarEventStart {
				return fmt.Errorf("checks calendar event %d may omit datetime only for the initial start event", index)
			}

			event.At = time.Time{}
		} else if event.At, err = time.Parse(time.RFC3339Nano, event.Datetime); err != nil {
			return fmt.Errorf("checks calendar event %d has invalid datetime: %w", index, err)
		}

		if index > 0 && !event.At.After(last) {
			return fmt.Errorf("checks calendar event %d must be later than the previous event", index)
		}

		last = event.At
	}

	return
}
