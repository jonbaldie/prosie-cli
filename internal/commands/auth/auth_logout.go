package authcmd

import (
	"flag"
	"fmt"
	"github.com/jonbaldie/prosie-cli/internal/command"
	"io"
	"os"

	"github.com/jonbaldie/prosie-cli/internal/auth"
)

func executeAuthLogout(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("logout", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	if err := fs.Parse(args); err != nil {
		return command.FlagError(c, err, printAuthLogoutHelp)
	}
	if err := (command.Args{Max: 0, Usage: "prosie auth logout [flags]"}).Validate(fs.Args()); err != nil {
		return command.FlagError(c, err, printAuthLogoutHelp)
	}

	res, err := auth.Logout(c.Ctx(), c.ConfigPath, c.HTTPClient)
	if err != nil {
		fmt.Fprintf(c.Err, "logout error: %v\n", err)
		return 1
	}

	if res.Status == "local_only" {
		fmt.Fprintln(c.Err, "Warning:", res.Message)
	}
	envTokenPresent := os.Getenv("PROSIE_API_TOKEN") != ""

	if *jsonFlag {
		output := map[string]any{
			"status":             res.Status,
			"message":            res.Message,
			"env_token_override": envTokenPresent,
		}
		_ = command.WriteJSON(c, output)
		return 0
	}

	if res.Status == "local_only" {
		fmt.Fprintln(c.Out, "Logged out from Prosie locally.")
	} else {
		fmt.Fprintln(c.Out, "Logged out from Prosie.")
	}
	if envTokenPresent {
		fmt.Fprintln(c.Out, "Note: PROSIE_API_TOKEN is still set in your environment.")
	}
	return 0
}

func printAuthLogoutHelp(c *command.Environment) {
	fmt.Fprint(c.Out, `Revoke the saved token and clear local credentials. Leave PROSIE_API_TOKEN unchanged.

Usage:
  prosie auth logout [flags]

Flags:
  -h, --help            Show help for command
      --json            Format output as JSON
`)
}
