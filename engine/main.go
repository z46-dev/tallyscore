package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/alexflint/go-arg"
	"github.com/z46-dev/golog"
	"github.com/z46-dev/tallyscore/engine/app"
	"github.com/z46-dev/tallyscore/engine/config"
	"github.com/z46-dev/tallyscore/engine/db"
	"github.com/z46-dev/tallyscore/engine/scheduler"
	"golang.org/x/term"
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
		ConfigFile     string              `arg:"-c,--config" help:"Path to config.json (default: ./config.json)" default:"./config.json"`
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

	if err = db.SyncUsers(); err != nil {
		log.Panicf("Failed to synchronize users: %v", err)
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
	var err error
	if err = config.Init(args.Users.ConfigFile); err != nil {
		log.Panicf("Failed to load configuration: %v", err)
	}

	if err = db.Init(); err != nil {
		log.Panicf("Failed to initialize database: %v", err)
	}

	if err = db.SyncTeams(); err != nil {
		log.Panicf("Failed to synchronize teams: %v", err)
	}

	if err = db.SyncUsers(); err != nil {
		log.Panicf("Failed to synchronize users: %v", err)
	}

	var users *usersCommand = args.Users
	switch {
	case users.Add != nil:
		var password string = users.Add.Password
		if password == "" {
			if users.NonInteractive {
				log.Panicf("A password is required with --non-interactive")
			}

			if password, err = promptPassword("New password: "); err != nil {
				log.Panicf("Could not read password: %v", err)
			}
		}

		if err = db.AddUser(users.Add.Username, users.Add.FullName, password); err != nil {
			log.Panicf("Could not add user: %v", err)
		}
	case users.Remove != nil:
		if !users.NonInteractive {
			var confirmed bool
			if confirmed, err = confirm("Remove user " + users.Remove.Username + "? [y/N] "); err != nil {
				log.Panicf("Could not read confirmation: %v", err)
			} else if !confirmed {
				return
			}
		}

		if err = db.RemoveUser(users.Remove.Username); err != nil {
			log.Panicf("Could not remove user: %v", err)
		}
	case users.Reset != nil:
		var password string = users.Reset.Password
		if password == "" {
			if users.NonInteractive {
				log.Panicf("A password is required with --non-interactive")
			}

			if password, err = promptPassword("New password: "); err != nil {
				log.Panicf("Could not read password: %v", err)
			}
		}

		if err = db.ResetUserPassword(users.Reset.Username, password); err != nil {
			log.Panicf("Could not reset password: %v", err)
		}
	case users.List != nil:
		var records []*db.User
		if records, err = db.Users.SelectAll(); err != nil {
			log.Panicf("Could not list users: %v", err)
		}

		var output []userSummary = make([]userSummary, 0, len(records))
		for _, user := range records {
			if user.Disabled {
				continue
			}

			var teams []string
			if err = json.Unmarshal([]byte(user.Teams), &teams); err != nil {
				log.Panicf("Could not read user teams: %v", err)
			}

			output = append(output, userSummary{Username: user.Username, FullName: user.FullName, Grader: user.Grader, Teams: teams})
		}

		if users.List.Json {
			var encoded []byte
			if encoded, err = json.MarshalIndent(output, "", "  "); err != nil {
				log.Panicf("Could not encode users: %v", err)
			}

			fmt.Println(string(encoded))
		} else {
			for _, user := range output {
				fmt.Printf("%-20s %-30s grader=%t teams=%v\n", user.Username, user.FullName, user.Grader, user.Teams)
			}
		}
	case users.Team != nil && users.Team.Add != nil:
		if err = db.SetUserTeam(users.Team.Add.Username, users.Team.Add.Team, true); err != nil {
			log.Panicf("Could not add user to team: %v", err)
		}
	case users.Team != nil && users.Team.Remove != nil:
		if err = db.SetUserTeam(users.Team.Remove.Username, users.Team.Remove.Team, false); err != nil {
			log.Panicf("Could not remove user from team: %v", err)
		}
	case users.Grader != nil:
		if err = db.SetUserGrader(users.Grader.Username, users.Grader.Grader); err != nil {
			log.Panicf("Could not update grader status: %v", err)
		}
	default:
		log.Panicf("No user command provided. Use --help for usage information.\n")
	}
}

func confirm(prompt string) (confirmed bool, err error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		err = fmt.Errorf("confirmation requires a terminal; use --non-interactive to skip it")
		return
	}

	fmt.Print(prompt)
	var answer string
	if answer, err = bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
		return
	}

	confirmed = strings.EqualFold(strings.TrimSpace(answer), "y") || strings.EqualFold(strings.TrimSpace(answer), "yes")
	return
}

type userSummary struct {
	Username string   `json:"username"`
	FullName string   `json:"full_name"`
	Grader   bool     `json:"grader"`
	Teams    []string `json:"teams"`
}

// promptPassword reads a password without echoing it when attached to a terminal.
func promptPassword(prompt string) (password string, err error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		err = fmt.Errorf("password cannot be prompted from non-terminal input")
		return
	}

	fmt.Print(prompt)
	var raw []byte
	if raw, err = term.ReadPassword(int(os.Stdin.Fd())); err != nil {
		return
	}

	fmt.Println()
	password = string(raw)
	return
}
