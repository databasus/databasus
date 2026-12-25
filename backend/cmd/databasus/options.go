package main

import (
	"flag"
	"io"

	"databasus-backend/internal/app"
)

const storageProbeFlagName = "test-storage"

const usage = `Usage of databasus:
  databasus [command] [options]

User management:
  --create-user       Create a user or the first administrator
  --create-api-token  Issue a personal token for an active account (only the token goes to stdout)
  --list-admins       List administrators
  --new-password      Change a user's password
Security:
  --disable-2fa       Disable the instance-wide requirement for email or authenticator codes.
                      Connected apps still require codes. Lost the app? Use --reset-2fa --email.
  --reset-2fa         Remove one user's authenticator app and recovery codes
Diagnostics:
  healthcheck         Check whether the server responds
  --test-storage      Test local storage
Options:
  --email             Required for --create-user, --create-api-token, --new-password and --reset-2fa
  --name              Defaults to the part of the email before @
  --password          Generated and shown once if omitted when creating a user
  --role              Required for --create-user: admin or member. The first user must be admin.
  --desktop-profile   Select a Desktop profile directory
  -h, -help, --help   Show help

Examples:
  databasus --create-user --email=alex@example.com --role=admin --name=Alex
  databasus --create-user --email=user@example.com --role=member --password="$PASSWORD"
  databasus --create-api-token --email=alex@example.com
  databasus --list-admins
  databasus --new-password="$PASSWORD" --email=alex@example.com
  databasus --disable-2fa
  databasus --reset-2fa --email=alex@example.com
  databasus healthcheck
  databasus --test-storage
Docker:
  docker exec databasus databasus --help
  docker exec databasus databasus --list-admins
`

type options struct {
	desktopProfile         *string
	shouldTestStorage      bool
	shouldListAdmins       bool
	shouldDisableTwoFactor bool
	shouldResetTwoFactor   bool
	shouldCreateUser       bool
	shouldCreateAPIToken   bool
	hasPassword            bool
	hasNewPassword         bool
	newPassword            string
	email                  string
	newUserPassword        string
	newUserRole            string
	newUserName            string
}

type commandKind string

const (
	commandServe        commandKind = "serve"
	commandProbeStorage commandKind = "probe-storage"
	commandConsole      commandKind = "console"
)

type selectedCommand struct {
	kind    commandKind
	console app.ConsoleCommand
}

func parseOptions(arguments []string, errorOutput io.Writer) (options, error) {
	flags := flag.NewFlagSet("databasus", flag.ContinueOnError)
	flags.SetOutput(errorOutput)
	flags.Usage = func() { _, _ = io.WriteString(flags.Output(), usage) }

	var parsedOptions options
	flags.Func("desktop-profile", "Select the Desktop profile directory", func(directory string) error {
		parsedOptions.desktopProfile = &directory
		return nil
	})

	flags.BoolVar(
		&parsedOptions.shouldTestStorage,
		storageProbeFlagName,
		false,
		"Save and delete a local storage probe",
	)
	flags.BoolVar(&parsedOptions.shouldListAdmins, "list-admins", false,
		"Print every administrator account of this instance")
	// The name carries a digit, unlike every other flag here, because it is the term an owner
	// locked out by a dead mail server searches for.
	flags.BoolVar(&parsedOptions.shouldDisableTwoFactor, "disable-2fa", false,
		"Disable the instance-wide second factor requirement")
	flags.BoolVar(&parsedOptions.shouldResetTwoFactor, "reset-2fa", false,
		"Remove the authenticator app and recovery codes of the account given by --email")
	flags.BoolVar(&parsedOptions.shouldCreateUser, "create-user", false,
		"Create an account with the given email and role")
	flags.BoolVar(&parsedOptions.shouldCreateAPIToken, "create-api-token", false, "Issue a personal API token")
	flags.StringVar(&parsedOptions.newPassword, "new-password", "", "Set a new password for the user")
	flags.StringVar(&parsedOptions.email, "email", "", "Account email")
	flags.StringVar(&parsedOptions.newUserPassword, "password", "", "Password of the account --create-user creates")
	flags.StringVar(
		&parsedOptions.newUserRole,
		"role",
		"",
		"Role of the account --create-user creates: admin or member",
	)
	flags.StringVar(&parsedOptions.newUserName, "name", "", "Display name of the account --create-user creates")

	err := flags.Parse(arguments)
	flags.Visit(func(option *flag.Flag) {
		switch option.Name {
		case "password":
			parsedOptions.hasPassword = true
		case "new-password":
			parsedOptions.hasNewPassword = true
		}
	})

	return parsedOptions, err
}

// selectCommand picks the first command flag in a fixed order and refuses a command that cannot run
// before any setting is read or the database is touched. --create-user is checked before
// --new-password, so a --new-password passed by mistake is refused instead of resetting some
// account's password.
func selectCommand(parsedOptions options) (selectedCommand, error) {
	switch {
	case parsedOptions.shouldTestStorage:
		return selectedCommand{kind: commandProbeStorage, console: app.ConsoleCommand{}}, nil
	case parsedOptions.shouldListAdmins:
		return newConsoleCommand(app.ConsoleCommand{Kind: app.ConsoleCommandListAdmins}), nil
	case parsedOptions.shouldCreateUser:
		if parsedOptions.hasNewPassword {
			return selectedCommand{}, ErrCreateUserTakesPassword
		}

		if parsedOptions.email == "" {
			return selectedCommand{}, ErrEmailMissing
		}

		return newConsoleCommand(app.ConsoleCommand{
			Kind:                   app.ConsoleCommandCreateUser,
			Email:                  parsedOptions.email,
			Password:               parsedOptions.newUserPassword,
			ShouldGeneratePassword: !parsedOptions.hasPassword,
			Role:                   parsedOptions.newUserRole,
			Name:                   parsedOptions.newUserName,
		}), nil
	case parsedOptions.hasNewPassword:
		if parsedOptions.email == "" {
			return selectedCommand{}, ErrEmailMissing
		}

		return newConsoleCommand(app.ConsoleCommand{
			Kind:        app.ConsoleCommandResetPassword,
			Email:       parsedOptions.email,
			NewPassword: parsedOptions.newPassword,
		}), nil
	case parsedOptions.shouldDisableTwoFactor:
		return newConsoleCommand(app.ConsoleCommand{Kind: app.ConsoleCommandDisableTwoFactor}), nil
	case parsedOptions.shouldResetTwoFactor:
		if parsedOptions.email == "" {
			return selectedCommand{}, ErrEmailMissing
		}

		return newConsoleCommand(app.ConsoleCommand{
			Kind:  app.ConsoleCommandResetTwoFactor,
			Email: parsedOptions.email,
		}), nil
	case parsedOptions.shouldCreateAPIToken:
		if parsedOptions.email == "" {
			return selectedCommand{}, ErrEmailMissing
		}

		return newConsoleCommand(app.ConsoleCommand{
			Kind: app.ConsoleCommandCreateAPIToken, Email: parsedOptions.email,
		}), nil
	default:
		return selectedCommand{kind: commandServe, console: app.ConsoleCommand{}}, nil
	}
}

func newConsoleCommand(command app.ConsoleCommand) selectedCommand {
	return selectedCommand{kind: commandConsole, console: command}
}
