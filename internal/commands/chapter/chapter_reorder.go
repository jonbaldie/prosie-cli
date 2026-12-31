package chaptercmd

import (
	"flag"
	"fmt"
	"github.com/jonbaldie/prosie-cli/internal/command"
	"io"
	"strings"
)

func executeChapterReorder(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("reorder", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	bookID, rest, err := command.ParseResourceArgs(fs, args, "book", command.Args{
		Min: 2, Max: -1, Usage: "prosie chapter reorder <book-id> <id1,id2,...> [flags]", Missing: "book ID and chapter order are required",
	})
	if err != nil {
		return command.FlagError(c, err, printChapterReorderHelp)
	}

	order, err := chapterOrder(rest)
	if err != nil {
		return command.FlagError(c, err, printChapterReorderHelp)
	}

	if len(order) == 0 {
		fmt.Fprintln(c.Err, "error: at least one chapter ID is required for reordering")
		return 1
	}

	cli, err := command.Client(c)
	if err != nil {
		fmt.Fprintf(c.Err, "authentication error: %v\n", err)
		return 1
	}

	chapters, err := cli.Chapters().ReorderChapters(c.Ctx(), bookID, order)
	if err != nil {
		fmt.Fprintf(c.Err, "error reordering chapters: %v\n", err)
		return 1
	}

	if *jsonFlag {
		_ = command.WriteJSON(c, chapters)
		return 0
	}

	fmt.Fprintf(c.Out, "Reordered %d chapters for book %d.\n", len(chapters), bookID)
	return 0
}

func printChapterReorderHelp(c *command.Environment) {
	help := `Reorder chapters in a book.

Usage:
  prosie chapter reorder <book-id> <id1,id2,...> [flags]

Flags:
  -h, --help   Show help for command
      --json   Format output as JSON
`
	fmt.Fprint(c.Out, help)
}

func chapterOrder(args []string) ([]int, error) {
	var order []int
	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			id, err := command.ParseResourceID("chapter", trimmed)
			if err != nil {
				return nil, err
			}
			order = append(order, id)
		}
	}

	return order, nil
}
