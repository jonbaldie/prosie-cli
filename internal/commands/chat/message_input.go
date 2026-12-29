package chatcmd

import (
	"flag"
	"fmt"
	"strings"

	"github.com/jonbaldie/prosie-cli/internal/client"
	"github.com/jonbaldie/prosie-cli/internal/command"
)

func messageInput(fs *flag.FlagSet, args []string) (client.TurnTarget, string, error) {
	var target client.TurnTarget
	conversation := fs.String("conversation", "", "Existing conversation ID to continue")
	fs.StringVar(conversation, "c", "", "Existing conversation ID to continue (shorthand)")
	fs.StringVar(&target.Title, "title", "", "Title for newly created conversation")

	pos, err := command.ParseFlagsAndArgs(fs, args, command.Args{Max: -1})
	if err != nil {
		return target, "", err
	}

	// The required arguments depend on --conversation, after flag parsing.
	visited := command.VisitedFlags(fs)
	if visited["conversation"] || visited["c"] {
		limits := command.Args{Min: 1, Max: -1, Missing: "message is required",
			Usage: fmt.Sprintf("prosie chat %s <message> [flags]", fs.Name())}
		if err := limits.Validate(pos); err != nil {
			return target, "", err
		}
		id, err := command.ParseResourceID("conversation", *conversation)
		if err != nil {
			return target, "", err
		}
		target.ConversationID = &id
		return target, strings.Join(pos, " "), nil
	}

	missing := "message is required"
	if len(pos) == 0 {
		missing = "book ID and message are required"
	}
	limits := command.Args{Min: 2, Max: -1, Missing: missing,
		Usage: fmt.Sprintf("prosie chat %s <book-id> <message> [flags]", fs.Name())}
	if err := limits.Validate(pos); err != nil {
		return target, "", err
	}
	target.BookID, err = command.ParseResourceID("book", pos[0])
	return target, strings.Join(pos[1:], " "), err
}
