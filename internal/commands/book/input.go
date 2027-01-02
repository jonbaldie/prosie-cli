package bookcmd

import (
	"flag"
	"fmt"
	"strconv"

	"github.com/jonbaldie/prosie-cli/internal/client"
	"github.com/jonbaldie/prosie-cli/internal/command"
)

type bookInput struct {
	subtitle, pov, tense, storySoFar *string
	lore, characters, proseStyle     *string
	series, targetWords              *int
	filter, noFilter                 *bool
}

func newBookInput(fs *flag.FlagSet) bookInput {
	story := fs.String("story-so-far", "", "Story so far")
	fs.StringVar(story, "premise", "", "Alias for --story-so-far")
	// Parse series IDs in decimal, just like positional IDs.
	var series int
	fs.Func("series", "Series ID", func(value string) error {
		var err error
		series, err = strconv.Atoi(value)
		return err
	})
	return bookInput{
		subtitle:    fs.String("subtitle", "", "Book subtitle"),
		series:      &series,
		pov:         fs.String("pov", "", "Point of view (first, second, third)"),
		tense:       fs.String("tense", "", "Tense (past, present, future)"),
		storySoFar:  story,
		lore:        fs.String("lore", "", "Lore and worldbuilding details"),
		characters:  fs.String("characters", "", "Characters description"),
		proseStyle:  fs.String("prose-style", "", "Prose style"),
		targetWords: fs.Int("target-words", 0, "Target word count"),
		filter:      fs.Bool("filter-using-story-so-far", true, "Filter with the story so far"),
		noFilter:    fs.Bool("no-filter-using-story-so-far", false, "Do not filter with the story so far"),
	}
}

func (input bookInput) storyFilter(visited map[string]bool) *bool {
	if !visited["filter-using-story-so-far"] && !visited["no-filter-using-story-so-far"] {
		return nil
	}
	enabled := *input.filter && !*input.noFilter
	return &enabled
}

func (input bookInput) createParams(fs *flag.FlagSet, title string) (client.CreateBookParams, error) {
	visited := command.VisitedFlags(fs)
	if visited["target-words"] && *input.targetWords <= 0 {
		return client.CreateBookParams{}, fmt.Errorf("error: --target-words must be a positive integer")
	}
	return client.CreateBookParams{Title: title, BookMetadata: input.metadata(visited, false)}, nil
}

// Updates can clear a field. Creation and import omit empty text so server defaults apply.
func (input bookInput) metadata(visited map[string]bool, updating bool) client.BookMetadata {
	storyFlag := "story-so-far"
	if visited["premise"] {
		storyFlag = "premise"
	}
	text := func(name string, value *string) *string {
		if updating {
			return command.Provided(visited, name, value)
		}
		return command.OptionalText(*value)
	}
	target := command.WordTarget(*input.targetWords)
	if updating {
		target = command.Provided(visited, "target-words", input.targetWords)
	}
	return client.BookMetadata{
		Subtitle:              text("subtitle", input.subtitle),
		SeriesID:              command.Provided(visited, "series", input.series),
		POV:                   text("pov", input.pov),
		Tense:                 text("tense", input.tense),
		StorySoFar:            text(storyFlag, input.storySoFar),
		Lore:                  text("lore", input.lore),
		Characters:            text("characters", input.characters),
		ProseStyle:            text("prose-style", input.proseStyle),
		TargetWordCount:       target,
		FilterUsingStorySoFar: input.storyFilter(visited),
	}
}

const bookMetadataHelp = `      --characters string             Characters description
      --filter-using-story-so-far     Filter with the story so far
  -h, --help                          Show help for command
      --json                          Format output as JSON
      --lore string                   Lore and worldbuilding details
      --no-filter-using-story-so-far  Do not filter with the story so far
      --pov string                    Point of view (first, second, third)
      --premise string                Alias for --story-so-far
      --prose-style string            Prose style
      --series int                    Series ID
      --story-so-far string           Story so far
      --subtitle string               Book subtitle
      --target-words int              Target word count
      --tense string                  Tense (past, present, future)
`
