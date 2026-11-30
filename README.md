# tallyscore

Scoring engine and dashboard

## Engine

The act of scoring something is a check. Checks belong to a single group. A group may have at least one item in it, be it a check or another group. This design allows for tree-like structures of checks and groups, however this tree cannot be cyclic. Configuration applied to a group is inherited by all its children. It can be overridden by a child group.

Scheduling of checks is done by one of two ways, and is applied to a group:

1. Window scheduling: Checks are scheduled to run every so often, e.g. every 5 minutes, every hour, etc. Once all checks in the group have completed or timed out, the group is considered complete. The next run of the group will be scheduled after the configured interval.
2. Cron scheduling: Checks are scheduled to run at specific times, e.g. every 56 seconds, every Monday at 5pm, etc. Timeouts for every check in the group must be configured such that the check will complete or timeout before the next scheduled run of the group.

Timeouts belong to a check but can influence how long a group may run for. A check returns a state, which is one of `pass`, `warn`, `fail`, `error`, or `timeout`.

Checks are implemented as Python scripts with an entry point function of `def run(data: dict) -> CheckResult:`. The engine passes effective inherited check data, overridden by team data, plus `data["team"]` and `data["check"]` namespaces. Use the `tallyscore` package to return a `CheckResult` object.

Each check run is stored as an event under a team-scoped path ID such as `team1/all/cron/uptime`. The configured score for every result is added to that team's cumulative score, and older events remain available as history. `scheduling_merge_strategy` controls whether equal schedules run independently (`never`), synchronize within a team (`team`), or synchronize across teams (`always`); synchronized groups remain separate runs and the next window begins after all finish.

The public API exposes `GET /api/v1/teams`, `/api/v1/teams/{teamID}`, `/api/v1/teams/{teamID}/groups`, `/api/v1/teams/{teamID}/checks`, `/api/v1/teams/{teamID}/checks/history?duration=24h`, `/api/v1/groups`, and `/api/v1/checks`. It returns check metadata and latest team results without exposing configured data maps, script paths, or event details.

Inject routes require a bearer token. `POST /api/v1/auth/login` accepts `{"username":"...","password":"..."}` and returns a token. Team users can list and view assigned injects with `GET /api/v1/teams/{teamID}/injects` and `GET /api/v1/teams/{teamID}/injects/{injectID}`. Submit quizzes as JSON with `{"answers":{"0":1}}`, external grading work as `{"text":"..."}`, and document uploads as multipart form data with a `file` field. Submission status is available at `GET /api/v1/teams/{teamID}/injects/{injectID}/submissions`.

Graders can inspect a submission at the same status route and post a grade to `POST /api/v1/teams/{teamID}/injects/{injectID}/grade` with `{"score":5,"feedback":"...","published":true}`. Until `published` is true, the team sees only that a submission exists. Publishing adds the grade to the team's cumulative score; unpublishing or changing a published grade adjusts that total. Uploaded documents are stored under `./inject_uploads`.

The CLI manages users with `tallyscore users add|remove|reset|list`, `tallyscore users team add|remove`, and `tallyscore users grader`. User passwords are stored as bcrypt hashes in the database; plaintext config passwords are used only to seed missing accounts.

## Dashboard
