package main

import (
	"context"

	"github.com/alexflint/go-arg"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tallyscore/engine/app"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
	"github.com/z46-dev/tallyscore/engine/scheduler"
)

type (
	addUserCommand struct {
		Username string `arg:"positional,required" help:"Username of the new user"`
		FullName string `arg:"-f,--full-name" help:"Full name of the new user (defaults to username if not provided)"`
		Password string `arg:"-p,--password" help:"Password for the new user (will prompt if not provided)"`
	}

	removeUserCommand struct {
		Username string `arg:"positional,required" help:"Username of the user to remove"`
	}

	resetUserCommand struct {
		Username string `arg:"positional,required" help:"Username of the user to reset"`
		Password string `arg:"-p,--password" help:"New password for the user (will prompt if not provided)"`
	}

	listenCommand struct {
		ConfigFile string `arg:"-c,--config" help:"Path to config.json (default: ./config.json)" default:"./config.json"`
	}

	listUsersCommand struct {
		Json bool `arg:"-j,--json" help:"Output users in JSON format"`
	}

	addUserToTeamCommand struct {
		Username string `arg:"positional,required" help:"Username of the user to add to the team"`
		Team     string `arg:"positional,required" help:"Name of the team to add the user to"`
	}

	removeUserFromTeamCommand struct {
		Username string `arg:"positional,required" help:"Username of the user to remove from the team"`
		Team     string `arg:"positional,required" help:"Name of the team to remove the user from"`
	}

	usersTeamCommand struct {
		Add    *addUserToTeamCommand      `arg:"subcommand:add"`
		Remove *removeUserFromTeamCommand `arg:"subcommand:remove"`
	}

	usersGraderCommand struct {
		Username string `arg:"positional,required" help:"Username of the user to set as grader"`
		Grader   bool   `arg:"-g,--grader" help:"Set the user as a grader (true) or not a grader (false)"`
	}

	usersCommand struct {
		Add            *addUserCommand     `arg:"subcommand:add"`
		Remove         *removeUserCommand  `arg:"subcommand:remove"`
		Reset          *resetUserCommand   `arg:"subcommand:reset"`
		List           *listUsersCommand   `arg:"subcommand:list"`
		Team           *usersTeamCommand   `arg:"subcommand:team"`
		Grader         *usersGraderCommand `arg:"subcommand:grader"`
		NonInteractive bool                `arg:"-n,--non-interactive" help:"Do not prompt for confirmation or password input"`
	}

	arguments struct {
		Listen *listenCommand `arg:"subcommand:listen"`
		Users  *usersCommand  `arg:"subcommand:users"`
	}
)

func main() {
	var (
		log    *golog.Logger = golog.New().Prefix("[TALLYSCORE]", golog.BoldGreen).Timestamp()
		args   arguments
		parser *arg.Parser
	)

	if parser = arg.MustParse(&args); parser.Subcommand() == nil {
		parser.Fail("missing subcommand")
	}

	switch {
	case args.Listen != nil:
		listen(args, log)
	case args.Users != nil:
		userCommand(args, log)
	default:
		log.Panicf("No subcommand provided. Use --help for usage information.\n")
	}
}

func listen(args arguments, log *golog.Logger) {
	var err error

	if err = config.Init(args.Listen.ConfigFile); err != nil {
		log.Panicf("Failed to load configuration: %v", err)
	}

	if err = config.InitAndValidateChecksConfig(); err != nil {
		log.Panicf("Failed to load checks configuration: %v", err)
	}

	if err = db.Init(); err != nil {
		log.Panicf("Failed to initialize database: %v", err)
	}

	if err = db.SyncTeams(); err != nil {
		log.Panicf("Failed to synchronize teams: %v", err)
	}

	if err = db.SyncInjects(); err != nil {
		log.Panicf("Failed to synchronize injects: %v", err)
	}

	if err = scheduler.Start(context.Background()); err != nil {
		log.Panicf("Failed to start scheduler: %v", err)
	}

	if err = app.Init(log); err != nil {
		log.Panicf("Failed to initialize application: %v", err)
	}
}

func userCommand(args arguments, log *golog.Logger) {
	// no op (yet)
}
