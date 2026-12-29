package generatecmd

import (
	"flag"
	"fmt"
	"github.com/jonbaldie/prosie-cli/internal/command"
	"io"
)

func executeGenerateReject(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("reject", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	id, _, err := command.ParseResourceArgs(fs, args, "chapter", command.Args{
		Min: 1, Max: 1, Usage: "prosie generate reject <chapter-id> [flags]", Missing: "chapter ID is required",
	})
	if err != nil {
		return command.FlagError(c, err, printGenerateRejectHelp)
	}

	cli, err := command.Client(c)
	if err != nil {
		fmt.Fprintf(c.Err, "authentication error: %v\n", err)
		return 1
	}

	ctx := c.Ctx()

	chapter, err := cli.Generation().RejectContinuation(ctx, id)
	if err != nil {
		fmt.Fprintf(c.Err, "error rejecting continuation: %v\n", err)
		return 1
	}

	if *jsonFlag {
		_ = command.WriteJSON(c, chapter)
		return 0
	}

	fmt.Fprintf(c.Out, "Reverted latest continuation for chapter %d.\n", id)
	return 0
}

// printGenerateRejectHelp prints help for the generate reject command.
func printGenerateRejectHelp(c *command.Environment) {
	help := `Revert the latest AI continuation on a chapter.

Usage:
  prosie generate reject <chapter-id> [flags]

Flags:
  -h, --help   Show help for command
      --json   Format output as JSON
`
	fmt.Fprint(c.Out, help)
}
