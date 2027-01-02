package bookcmd

import (
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/jonbaldie/prosie-cli/internal/client"
	"github.com/jonbaldie/prosie-cli/internal/command"
)

func executeBookUpdate(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	title := fs.String("title", "", "Book title")
	input := newBookInput(fs)
	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	posArgs, err := command.ParseFlagsAndArgs(fs, args, command.Args{
		Min: 1, Max: 1, Usage: "prosie book update <id> [flags]", Missing: "book ID is required",
	})
	if err != nil {
		return command.FlagError(c, err, printBookUpdateHelp)
	}

	id, err := strconv.Atoi(posArgs[0])
	if err != nil {
		fmt.Fprintf(c.Err, "error: invalid book ID %q: must be an integer\n", posArgs[0])
		return 1
	}

	visited := command.VisitedFlags(fs)
	params := client.UpdateBookParams{
		Title:        command.Provided(visited, "title", title),
		BookMetadata: input.metadata(visited, true),
	}
	if params == (client.UpdateBookParams{}) {
		fmt.Fprintln(c.Err, "error: at least one field flag is required. See 'prosie book update --help'.")
		return 1
	}

	cli, err := command.Client(c)
	if err != nil {
		fmt.Fprintf(c.Err, "authentication error: %v\n", err)
		return 1
	}

	book, err := cli.Books().UpdateBook(c.Ctx(), id, params)
	if err != nil {
		fmt.Fprintf(c.Err, "error updating book: %v\n", err)
		return 1
	}

	if *jsonFlag {
		_ = command.WriteJSON(c, book)
		return 0
	}

	fmt.Fprintf(c.Out, "Updated book %d (%q).\n", book.ID, book.Title)
	return 0
}

func printBookUpdateHelp(c *command.Environment) {
	help := `Update an existing book.

Usage:
  prosie book update <id> [flags]

Flags:
` + bookMetadataHelp + `      --title string                  Book title
`
	fmt.Fprint(c.Out, help)
}
