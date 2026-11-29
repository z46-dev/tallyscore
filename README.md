# tallyscore

Scoring engine and dashboard

## Engine

The act of scoring something is a check. Checks belong to a single group. A group may have at least one item in it, be it a check or another group. This design allows for tree-like structures of checks and groups, however this tree cannot be cyclic. Configuration applied to a group is inherited by all its children. It can be overridden by a child group.

Scheduling of checks is done by one of two ways, and is applied to a group:

1. Window scheduling: Checks are scheduled to run every so often, e.g. every 5 minutes, every hour, etc. Once all checks in the group have completed or timed out, the group is considered complete. The next run of the group will be scheduled after the configured interval.
2. Cron scheduling: Checks are scheduled to run at specific times, e.g. every 56 seconds, every Monday at 5pm, etc. Timeouts for every check in the group must be configured such that the check will complete or timeout before the next scheduled run of the group.

Timeouts belong to a check but can influence how long a group may run for. A check returns a state, which is one of `pass`, `warn`, `fail`, `error`, or `timeout`.

Checks are implemented as Python scripts with an entry point function of `def run(data: dict) -> CheckResult:`. The engine passes the check's effective inherited data and uses the `tallyscore` package to return a `CheckResult` object.

## Dashboard
