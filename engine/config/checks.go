package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
)

// Expects Conf to be loaded first
func InitAndValidateChecksConfig() (err error) {
	// Validate

	// Ensure that for any given group it has at least one check and or at least one subgroup
	// Map merging is shallow
	var dive func(group *GroupConfig, data map[string]any) (errs []error)
	dive = func(group *GroupConfig, data map[string]any) (errs []error) {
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
			check.ID = checkID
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
	for groupID, group := range Conf.Checks.Groups {
		group.ID = groupID

		if group.Data == nil {
			group.Data = make(map[string]any)
		}

		allErrs = append(allErrs, dive(group, nil)...)
	}

	if len(allErrs) > 0 {
		err = fmt.Errorf("checks config validation failed with %d errors: %v", len(allErrs), errors.Join(allErrs...))
	}

	return
}
