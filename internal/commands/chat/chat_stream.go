package chatcmd

import (
	"flag"
	"fmt"
	"io"

	"github.com/jonbaldie/prosie-cli/internal/command"
)

func executeChatStream(c *command.Environment, args []string) int {
	fs := flag.NewFlagSet("stream", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	jsonFlag := fs.Bool("json", c.JSON, "Output in JSON format")

	target, message, err := messageInput(fs, args)
	if err != nil {
		return command.FlagError(c, err, printChatStreamHelp)
	}

	streamed := false
	onToken := func(token string) {
		streamed = true
		fmt.Fprint(c.Out, token)
	}
	if *jsonFlag {
		onToken = func(token string) {}
	}

	result := sendTurn(c, target, message, onToken)
	if result == nil {
		if streamed {
			fmt.Fprintln(c.Out)
		}
		return 1
	}

	if *jsonFlag {
		writeTurnJSON(c, result)
		return 0
	}

	fmt.Fprintln(c.Out)
	return 0
}

func printChatStreamHelp(c *command.Environment) {
	help := `Stream assistant response tokens in real time.

Usage:
  prosie chat stream <book-id> <message> [flags]
  prosie chat stream --conversation <id> <message> [flags]

Flags:
  -c, --conversation string   Existing conversation ID to continue
  -h, --help                  Show help for command
      --json                  Format output as JSON (disables token streaming)
      --title string          Title for new conversation thread
`
	fmt.Fprint(c.Out, help)
}
