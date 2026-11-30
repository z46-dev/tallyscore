package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/z46-dev/tallyscore/engine/config"
)

type scheduledCheck struct {
	config *config.CheckConfig
	id     string
	teamID string
	data   map[string]any
}

type runUnit struct {
	groupID   string
	groupName string
	teamID    string
	schedule  *config.GroupScheduleConfig
	checks    []scheduledCheck
}

type scheduleBatch struct {
	schedule *config.GroupScheduleConfig
	groups   []runUnit
	cron     cron.Schedule
}

// Start expands configured group templates for each team and starts their scheduled runs.
func Start(ctx context.Context) (err error) {
	var units []runUnit
	for teamID, team := range config.Conf.Teams {
		if team == nil {
			err = fmt.Errorf("team %s has no configuration", teamID)
			return
		}

		for _, groupID := range team.Groups {
			var group *config.GroupConfig
			if group = config.Conf.Checks.Groups[groupID]; group == nil {
				err = fmt.Errorf("team %s references unknown group %s", teamID, groupID)
				return
			}

			units = append(units, expandGroup(teamID, team, group, groupID)...)
		}
	}

	var batches []scheduleBatch
	if batches, err = mergeSchedules(units, config.Conf.Checks.SchedulingMergeStrategy); err != nil {
		return
	}

	for _, batch := range batches {
		go runSchedule(ctx, batch)
	}

	return
}

// expandGroup creates a team-scoped scheduling unit and recurses into schedule overrides.
func expandGroup(teamID string, team *config.TeamConfig, group *config.GroupConfig, groupPath string) (units []runUnit) {
	if group.Schedule != nil {
		var unit runUnit
		unit.groupID = teamID + "/" + groupPath
		unit.groupName = group.Name
		unit.teamID = teamID
		unit.schedule = group.Schedule
		unit.checks = checksForSchedule(teamID, team, group, group.Schedule, groupPath)
		if len(unit.checks) > 0 {
			units = append(units, unit)
		}
	}

	for subgroupID, subgroup := range group.Groups {
		if subgroup.Schedule != group.Schedule || group.Schedule == nil {
			units = append(units, expandGroup(teamID, team, subgroup, groupPath+"/"+subgroupID)...)
		}
	}

	return
}

// checksForSchedule collects a group's checks and same-schedule descendants for one team.
func checksForSchedule(teamID string, team *config.TeamConfig, group *config.GroupConfig, schedule *config.GroupScheduleConfig, groupPath string) (checks []scheduledCheck) {
	for checkID, check := range group.Checks {
		var data map[string]any = make(map[string]any, len(check.Data)+len(team.Data)+2)
		for key, value := range check.Data {
			data[key] = value
		}
		for key, value := range team.Data {
			data[key] = value
		}
		data["team"] = map[string]any{
			"id":          teamID,
			"name":        team.Name,
			"description": team.Description,
			"data":        team.Data,
		}
		data["check"] = check.Data
		checks = append(checks, scheduledCheck{
			config: check,
			id:     teamID + "/" + groupPath + "/" + checkID,
			teamID: teamID,
			data:   data,
		})
	}

	for subgroupID, subgroup := range group.Groups {
		if subgroup.Schedule == schedule {
			checks = append(checks, checksForSchedule(teamID, team, subgroup, schedule, groupPath+"/"+subgroupID)...)
		}
	}

	return
}

// mergeSchedules batches group runs according to the configured merge strategy.
func mergeSchedules(units []runUnit, strategy config.SchedulingMergeStrategy) (batches []scheduleBatch, err error) {
	var batchIndexes map[string]int = make(map[string]int)
	for index, unit := range units {
		var key string = scheduleKey(unit.schedule)
		switch strategy {
		case config.SchedulingMergeStrategyNever:
			key = fmt.Sprintf("%s#%d", key, index)
		case config.SchedulingMergeStrategyTeam:
			key = unit.teamID + "#" + key
		case config.SchedulingMergeStrategyAlways:
		default:
			err = fmt.Errorf("unknown scheduling merge strategy %q", strategy)
			return
		}

		var batchIndex int
		if existingIndex, ok := batchIndexes[key]; ok {
			batchIndex = existingIndex
			batches[batchIndex].groups = append(batches[batchIndex].groups, unit)
		} else {
			batchIndex = len(batches)
			batchIndexes[key] = batchIndex
			batches = append(batches, scheduleBatch{schedule: unit.schedule, groups: []runUnit{unit}})
		}
	}

	for index := range batches {
		if batches[index].schedule.Kind == config.GroupScheduleKindCron {
			if batches[index].cron, err = cron.ParseStandard(batches[index].schedule.CronExpression); err != nil {
				err = fmt.Errorf("invalid cron schedule for group %s: %w", batches[index].groups[0].groupID, err)
				return
			}
		} else if batches[index].schedule.Kind != config.GroupScheduleKindWindow || batches[index].schedule.WindowSeconds <= 0 {
			err = fmt.Errorf("invalid schedule for group %s", batches[index].groups[0].groupID)
			return
		}
	}

	return
}

// scheduleKey returns a stable key for groups with matching schedule values.
func scheduleKey(schedule *config.GroupScheduleConfig) (key string) {
	if schedule.Kind == config.GroupScheduleKindWindow {
		key = fmt.Sprintf("window:%d", schedule.WindowSeconds)
	} else {
		key = "cron:" + schedule.CronExpression
	}
	return
}

// runSchedule waits for each group's completion before starting the next merged schedule run.
func runSchedule(ctx context.Context, batch scheduleBatch) {
	for {
		if !waitForCalendarStart(ctx) {
			return
		}

		if batch.schedule.Kind == config.GroupScheduleKindWindow {
			runBatch(ctx, batch)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(batch.schedule.WindowSeconds) * time.Second):
			}
			continue
		}

		var nextRun time.Time = batch.cron.Next(time.Now())
		if nextRun.IsZero() {
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(nextRun)):
		}

		if ctx.Err() != nil {
			return
		}

		if calendarActiveAt(time.Now()) {
			runBatch(ctx, batch)
		}
	}
}

// calendarActiveAt reports whether global check scheduling is enabled at the given time.
func calendarActiveAt(now time.Time) (active bool) {
	var calendar []config.CalendarEventConfig = config.Conf.Checks.Calendar
	if len(calendar) == 0 {
		return true
	}

	for _, event := range calendar {
		if event.At.After(now) {
			break
		}

		active = event.Event == config.CalendarEventStart
	}

	return
}

// waitForCalendarStart waits for the next enabled period, or returns false when none remains.
func waitForCalendarStart(ctx context.Context) bool {
	for {
		var now time.Time = time.Now()
		if calendarActiveAt(now) {
			return true
		}

		var nextStart time.Time
		for _, event := range config.Conf.Checks.Calendar {
			if event.Event == config.CalendarEventStart && event.At.After(now) {
				nextStart = event.At
				break
			}
		}

		if nextStart.IsZero() {
			return false
		}

		select {
		case <-ctx.Done():
			return false
		case <-time.After(time.Until(nextStart)):
		}
	}
}

// runBatch runs separately identified groups concurrently and waits for all of them to finish.
func runBatch(ctx context.Context, batch scheduleBatch) {
	var wg sync.WaitGroup
	for _, unit := range batch.groups {
		wg.Go(func() {
			runChecks(ctx, unit)
		})
	}

	wg.Wait()
}
