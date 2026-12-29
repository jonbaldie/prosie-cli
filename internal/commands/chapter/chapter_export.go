package chaptercmd

import (
	"flag"
	"fmt"
	"github.com/jonbaldie/prosie-cli/internal/command"
	"io"
)

func executeChapterExport(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	output := fs.String("output", "", "Write output to a file instead of stdout")
	fs.StringVar(output, "o", "", "Write output to a file instead of stdout (shorthand)")
	format := fs.String("format", "markdown", "Export format (markdown, docx)")
	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	id, _, err := command.ParseResourceArgs(fs, args, "chapter", command.Args{
		Min: 1, Max: 1, Usage: "prosie chapter export <id> [flags]", Missing: "chapter ID is required",
	})
	if err != nil {
		return command.FlagError(c, err, printChapterExportHelp)
	}

	formatValue, err := command.NormalizeExportFormat(*format)
	if err != nil {
		fmt.Fprintln(c.Err, err)
		return 1
	}

	cli, err := command.Client(c)
	if err != nil {
		fmt.Fprintf(c.Err, "authentication error: %v\n", err)
		return 1
	}

	data, err := cli.Chapters().ExportChapter(c.Ctx(), id, formatValue)
	if err != nil {
		fmt.Fprintf(c.Err, "error exporting chapter: %v\n", err)
		return 1
	}

	return command.ExportProse(c, fmt.Sprintf("chapter %d", id), id, *output, formatValue, data, *jsonFlag)
}

func printChapterExportHelp(c *command.Environment) {
	help := `Export chapter prose to stdout or a file.

Usage:
  prosie chapter export <id> [flags]

Flags:
      --format string   Export format (markdown, docx) (default "markdown")
  -h, --help            Show help for command
      --json            Format output as JSON (DOCX content is base64, with "encoding": "base64")
  -o, --output string   Write output to a file instead of stdout
`
	fmt.Fprint(c.Out, help)
}
