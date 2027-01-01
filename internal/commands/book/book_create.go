package bookcmd

import (
	"flag"
	"fmt"
	"io"

	"github.com/jonbaldie/prosie-cli/internal/command"
)

func executeBookCreate(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("create", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	title := fs.String("title", "", "Book title (required)")
	input := newBookInput(fs)
	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	if _, err := command.ParseFlagsAndArgs(fs, args, command.Args{Max: 0, Usage: "prosie book create --title <title> [flags]"}); err != nil {
		return command.FlagError(c, err, printBookCreateHelp)
	}

	if *title == "" {
		fmt.Fprintln(c.Err, "error: --title is required")
		return 1
	}

	params, err := input.createParams(fs, *title)
	if err != nil {
		fmt.Fprintln(c.Err, err)
		return 1
	}

	cli, err := command.Client(c)
	if err != nil {
		fmt.Fprintf(c.Err, "authentication error: %v\n", err)
		return 1
	}

	book, err := cli.Books().CreateBook(c.Ctx(), params)
	if err != nil {
		fmt.Fprintf(c.Err, "error creating book: %v\n", err)
		return 1
	}

	if *jsonFlag {
		_ = command.WriteJSON(c, book)
		return 0
	}

	fmt.Fprintf(c.Out, "Created book %q (ID: %d).\n", book.Title, book.ID)
	return 0
}

func printBookCreateHelp(c *command.Environment) {
	help := `Create a new book.

Usage:
  prosie book create --title <title> [flags]

Flags:
` + bookMetadataHelp + `      --title string                  Book title (required)
`
	fmt.Fprint(c.Out, help)
}
