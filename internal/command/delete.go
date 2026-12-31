package command

import (
	"context"
	"fmt"

	"github.com/jonbaldie/prosie-cli/internal/client"
)

type DeleteOptions struct {
	Resource string
	ID       int
	Yes      bool
	JSON     bool
}

func ExecuteDelete(c *Environment, opts DeleteOptions, deleteFn func(context.Context, *client.Client) error) int {
	if !ConfirmDeletion(c, opts.Yes, opts.Resource, opts.ID) {
		return 0
	}
	cli, err := Client(c)
	if err != nil {
		fmt.Fprintf(c.Err, "authentication error: %v\n", err)
		return 1
	}
	if err := deleteFn(c.Ctx(), cli); err != nil {
		fmt.Fprintf(c.Err, "error deleting %s: %v\n", opts.Resource, err)
		return 1
	}
	if opts.JSON {
		_ = WriteJSON(c, map[string]any{"id": opts.ID, "deleted": true})
		return 0
	}
	fmt.Fprintf(c.Out, "Deleted %s %d.\n", opts.Resource, opts.ID)
	return 0
}
