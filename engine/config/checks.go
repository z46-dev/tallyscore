package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"strings"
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

	if len(allErrs) > 0 {
		err = fmt.Errorf("checks config validation failed with %d errors: %v", len(allErrs), errors.Join(allErrs...))
	}

	return
}
