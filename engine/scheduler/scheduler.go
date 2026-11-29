package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tallyscore/engine/config"
)

type runUnit struct {
	group    *config.GroupConfig
	schedule *config.GroupScheduleConfig
	checks   []*config.CheckConfig
	cron     cron.Schedule
}

// Start validates schedules and starts one loop for each independently scheduled group tree.
func Start(ctx context.Context, log *golog.Logger) (err error) {
	var (
		units     []runUnit
		findUnits func(group *config.GroupConfig)
	)

	findUnits = func(group *config.GroupConfig) {
		if group.Schedule != nil {
			var unit runUnit
			unit.group = group
			unit.schedule = group.Schedule
			unit.checks = checksForSchedule(group, group.Schedule)

			if len(unit.checks) > 0 {
				switch group.Schedule.Kind {
				case config.GroupScheduleKindWindow:
					if group.Schedule.WindowSeconds <= 0 {
						err = fmt.Errorf("invalid window schedule for group %s", group.ID)
						return
					}
				case config.GroupScheduleKindCron:
					if unit.cron, err = cron.ParseStandard(group.Schedule.CronExpression); err != nil {
						err = fmt.Errorf("invalid cron schedule for group %s: %w", group.ID, err)
						return
					}
				default:
					err = fmt.Errorf("unknown schedule kind %q for group %s", group.Schedule.Kind, group.ID)
					return
				}

				units = append(units, unit)
			}
		}

		for _, subgroup := range group.Groups {
			if subgroup.Schedule != group.Schedule || group.Schedule == nil {
				findUnits(subgroup)
				if err != nil {
					return
				}
			}
		}
	}

	for _, group := range config.Conf.Checks.Groups {
		findUnits(group)
		if err != nil {
			return
		}
	}

	for _, unit := range units {
		go runSchedule(ctx, log, unit)
	}

	return
}

// checksForSchedule collects checks that inherit this group's schedule, stopping at overrides.
func checksForSchedule(group *config.GroupConfig, schedule *config.GroupScheduleConfig) (checks []*config.CheckConfig) {
	for _, check := range group.Checks {
		checks = append(checks, check)
	}

	for _, subgroup := range group.Groups {
		if subgroup.Schedule == schedule {
			checks = append(checks, checksForSchedule(subgroup, schedule)...)
		}
	}

	return
}

// runSchedule executes a group's checks on its window or cron schedule without overlapping runs.
func runSchedule(ctx context.Context, log *golog.Logger, unit runUnit) {
	for {
		if unit.schedule.Kind == config.GroupScheduleKindWindow {
			runChecks(ctx, log, unit)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(unit.schedule.WindowSeconds) * time.Second):
			}

			continue
		}

		var nextRun time.Time = unit.cron.Next(time.Now())
		if nextRun.IsZero() {
			log.Errorf("Cron schedule for group %s has no upcoming run time\n", unit.group.ID)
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

		runChecks(ctx, log, unit)
	}
}
