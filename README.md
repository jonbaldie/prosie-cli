# prosie-cli

Official command-line interface for [Prosie](https://prosie.app).

## Overview

`prosie` is a command-line tool to manage books, chapters, and AI generation directly from your terminal.

## Installation

### Homebrew (macOS & Linux)

```bash
brew install jonbaldie/tap/prosie
```

### Pre-built Binaries

Download pre-built static binaries from [GitHub Releases](https://github.com/jonbaldie/prosie-cli/releases).

### Local Builds

A plain `go build` from a checkout with no changes, tracked or untracked, at an exact `v` release tag reports that tag's version. Go records this version in the binary at build time, so the binary reports the same version in all directories. A build without an exact release tag, a build with changes, a build without Git, `go run`, and `go build -buildvcs=false` report `0.0.0-dev`. The local release script uses the same fallback when it cannot find a tag. Pass a version to `scripts/build-release.sh` to set one explicitly.

## Authentication

Log in with your browser using the OAuth 2.0 device authorization flow:

```bash
prosie auth login
```

Alternatively, set an environment variable:

```bash
export PROSIE_API_TOKEN="your_personal_access_token"
```

Use HTTPS for `PROSIE_API_URL`. For local development, HTTP also works with `localhost` or a loopback IP address. Redirects and the browser approval URL must use the same scheme, host and port as the API.

## Usage

Commands reject extra positional arguments with exit code 1 before they send an API request. For example, `prosie book delete 1 2 3` does not delete any books. Use one command for each book. `chapter reorder`, `chat send`, and `chat stream` still accept variable argument counts. See [release notes](docs/release-notes.md).

```bash
# Books
prosie book list
prosie book show <id>
prosie book create --title "My Novel"
prosie book export <id>
prosie book export <id> --format docx -o my-novel.docx

# Chapters
prosie chapter list <book-id>
prosie chapter show <id>

# AI Generation
prosie generate continue <chapter-id>
prosie generate continue <chapter-id> --instruction "Write the closing scene; resolve every open thread." --words 900
prosie generate rewrite <chapter-id>
prosie generate undo <chapter-id>
prosie generate summarize <chapter-id>

# LLM settings
prosie llm show
prosie llm show --json
prosie llm models
prosie llm models --json
prosie llm update --provider openrouter --model openai/gpt-5.6-luna
prosie llm update --provider openrouter --model openai/gpt-5.6-luna --json
```

## LLM settings

Use `prosie llm update` to change the provider or model. To store provider
keys, set one or more of these environment variables before you run the
command:

- `PROSIE_OPENAI_API_KEY`
- `PROSIE_ANTHROPIC_API_KEY`
- `PROSIE_OPENROUTER_API_KEY`

The CLI does not accept keys as command arguments and never returns stored
key values. `prosie llm show` reports only whether each key is configured.

## Steering a continuation

`generate continue` uses the book's prior chapters as context and, by default,
asks the model for the next scene. To direct the continuation, pass
`--instruction` with the prompt you want honoured (for example, an ending). Use
`--words <n>` as a soft length target and `--lines <n>` as a hard cap on the
generated lines. Note that the book premise and the current chapter's summary
are not currently part of the continuation prompt, so put final-scene
constraints in `--instruction` rather than in chapter metadata.

`--length w900` sets a soft target of 900 words; `--length 12` sets a
12-line limit. When `--words` or `--lines` is also set, the API uses those
flags in preference to `--length`.

## Generation conflicts

If another session changes a chapter during generation, the API can reject the save. The command exits with code 1 and writes the error and unsaved generated text to standard error. JSON and non-streaming commands leave standard output empty. Streaming commands may already have printed provisional tokens; those tokens do not confirm a save. Copy any text you want to keep before retrying.

## Saved books and exports

Use `book create`, `book update` or `book import` to set writing details and series membership.
For example, `prosie book update 7 --series 3 --pov third --tense past --prose-style "Short sentences"` changes only those four fields.
Use `--story-so-far` (or its alias `--premise`) for the story summary.
Use `--filter-using-story-so-far` to enable filtering or `--no-filter-using-story-so-far` to disable it.
If you omit both flags, the request leaves that setting unchanged.

`book create --json` includes the saved book defaults and initial chapters. A new book starts with Chapter 1. `book show <id> --json` reports the same saved state.

`chapter reorder <book-id> <id1,id2,...>` puts the selected chapters first. Omitted chapters follow in their existing order. Repeated IDs and IDs from other books are ignored.

`chapter create` and `chapter update` accept prose through `--content` or `--file`. Use `--file -` to read standard input. `generate rewrite` accepts `--selection` or `--selection-file`; use `--selection-file -` to read standard input. Do not combine non-empty inline prose with a file path. Text from each source keeps its spaces and line breaks.

New export files use owner-only permissions. Existing regular files keep their permissions. Export rejects symbolic links and special files except `/dev/stdout`.

Book and chapter Markdown exports keep paragraph boundaries from plain text and HTML.

The API accepts DOCX imports up to 12 MiB and limits the expanded document XML to 12 MiB.

DOCX is binary. When you use `--format docx --json` without `--output`, `content` is standard base64 and the object includes `"encoding": "base64"`. Decode `content` to get the exact document bytes. `bytes` is the length of the decoded document. Markdown JSON output has no `encoding` field.

To save a personal access token, pipe one line from your password manager into `prosie auth login --token-stdin`. The deprecated `--token` flag exposes the value in process listings and shell history.

`prosie auth logout` asks the saved server to revoke the saved token, then removes the local credentials. It waits up to five seconds. Without a saved server URL, it does not send the token. It ignores environment overrides for this request and leaves `PROSIE_API_TOKEN` set. If the server cannot confirm revocation, logout still clears the local file and exits 0. It writes a warning to stderr and returns `local_only` in JSON. Check the API tokens page and revoke the token there if necessary.

Use `prosie auth login --help`, `prosie auth status --help`, or `prosie auth logout --help` to see authentication options without starting an authentication action.
