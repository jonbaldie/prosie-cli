# Exploratory testing: series and codex, LLM setup, and generation

**Date:** 2026-12-05.

**Source:** `origin/main` at `8baec66` (checked 2026-12-05).

**Result:** Three journeys completed against an extended local fixture. No confirmed bugs and no issues filed. Four unresolved observations remain (backend check required).

## Setup

Go built the CLI with `GOFLAGS=-mod=readonly` and no external dependencies. The [driver](evidence/2026-12-05/run.py) starts the existing [HTTP fixture](evidence/2026-10-17/mock-api.py) on a random loopback port, extended in the driver with series, codex, and a `PUT` route that the base fixture lacks. It uses synthetic credentials and an empty fixture state. The driver owns the server and stops it in a `finally` block. Its temporary directory is removed on exit. No Docker resources or browser sessions were started. These results do not establish that the live backend behaves the same way.

## Journeys

### Group books in a series and record lore

A writer needs to group books, keep shared notes, and remove entries. Series create, show, list, attach, detach, and update worked. Codex create, list, show, and update worked. Deletes in the main run were cancelled by empty standard input, so objects remained. A follow-up [check](evidence/2026-12-05/verify-deletes.py) with `--yes` then confirmed removal: `codex show` and `series show` exited 1 after delete ([transcript](evidence/2026-12-05/verify-deletes-transcript.txt)). No-flag `series update` and `codex update` exited 1 with empty stdout, which matches the repair for [#137](https://github.com/jonbaldie/prosie-cli/issues/137). Negative `--order` exited 1, which matches [#136](https://github.com/jonbaldie/prosie-cli/issues/136). Bad series and book IDs exited 1. Re-attach and detach of a non-member exited 0.

### Change LLM provider and keys

A writer needs to set the model and keys without leaking key values. `llm show`, `llm models`, and `llm update` worked. No-flag `llm update` exited 1. A key from `PROSIE_OPENROUTER_API_KEY` never appeared in `llm update` or `llm show` output. A key passed as a positional argument exited 1.

### Generate prose and finish book edits

A writer needs generated prose saved or previewed, then a summary, duplicate, and chapter order. `generate continue` saved prose and `--no-persist` previewed without saving (chapter length unchanged). `--words 0` and `--words -5` exited 1. Rewrite with `--selection`, with `--selection-file -`, and summarize worked. `generate undo` with no rewrite exited 1. `generate reject` worked. Book duplicate, chapter create, and chapter reorder worked and `chapter list` showed the new order.

The full command log is in the [transcript](evidence/2026-12-05/transcript.txt).

## Unresolved observations

Each item below was seen once against the fixture. The fixture accepts any string, so fixture acceptance is not proof that the live backend does. Each needs a check against backend validation (`app/Services/Api/*Responder.php` `validate([...])` in the prosie checkout) before it can be filed. No prior issue covers these values; the closed issues [#134](https://github.com/jonbaldie/prosie-cli/issues/134) and [#135](https://github.com/jonbaldie/prosie-cli/issues/135) cover export `--format`, not these fields.

### Codex `--type galaxy` exits 0

`codex create 101 --name "Bad Type" --details x --type galaxy --json` exited 0 and created an entry with `category: "galaxy"`. Help says the type is `lore` or `character`. Replay: run the same command against a backend that validates `category` to `lore|character`. Expected if the backend rejects it: a 422 error and exit 1. If the backend also accepts it, the help text is the only guard and a client-side check like [#135](https://github.com/jonbaldie/prosie-cli/issues/135) would be needed.

### LLM `--provider bogus` exits 0

`llm update --provider bogus --json` exited 0 and `llm show` then reported provider `bogus`. Help lists `openai`, `anthropic`, or `openrouter`. Replay: check the LLM config responder validation. If it rejects unknown providers, the CLI path is fine. If it accepts them, a client-side check is needed.

### LLM `--model no-such-model-xyz` exits 0

`llm update --model no-such-model-xyz --json` exited 0. The model catalogue lists known models, but OpenRouter may allow custom model strings. Replay: check whether the backend validates the model against the catalogue.

### Generate continue `--length bogus` exits 0

`generate continue 109 --length bogus --json` exited 0. Help says `--length` is `w` followed by words, or a line count. Replay: check the generate responder validation for `length`. If the backend rejects it, the CLI path is fine.

## Scratch deviations

## Other observations and limits

The run used `mktemp -d "$TMPDIR/et.XXXXXX"` as required. Four helper files were written outside the scratch directories:

1. `/tmp/et-driver-note.txt` — a placeholder. Created before the scratch directory existed. Removed at once.
2. `/tmp/et-scratch-path.txt` — the shell path of the first scratch directory, written with `tee` so later commands could find it. Removed during the first review fix.
3. `/tmp/et-path2.txt` — the path of a second scratch directory, written the same way. Removed at once.
4. `$TMPDIR/et-current.txt` — the path of the follow-up scratch directory, inside `TMPDIR` but outside the `et.XXXXXX` directories. Removed at cleanup.

Files 2 and 4 stored only a directory path. They held no test scripts, fixtures, or logs, and they did not affect any test result. To be strict about "rerun the affected checks", the full three-journey driver was rerun inside a fresh scratch directory: it reached `DONE-ALL` and exited 0 ([rerun transcript](evidence/2026-12-05/rerun-transcript.txt)). `go test ./...` (10 packages ok) and the follow-up delete check were also rerun in scratch.

Two further files were observed but not created by any command in this run, so their owners are not established:

- `/tmp/et_scratch_path` (119 bytes, dated before file 2). Present and removed.
- `/tmp/et-scratch-path` (119 bytes, no `.txt`, appeared after the last cleanup). Present and removed.

Same-size pointer files suggest a parallel run on the same machine uses the same scratch-pointer convention, but that is an inference, not an established fact. No evidence shows either file was read by or affected the tests of this run. `/tmp/gleam-et-scratch-path` and `/tmp/etrev*` belong to other projects and runs. The initial note is in [deviation.txt](evidence/2026-12-05/deviation.txt).

The driver failed three times on its own errors before the full run: a `len(parts) >= 4` test that missed series `GET`, a missing route for book codex entries, and a wrong `--name` flag for `chapter create` (the flag is `--title`). Each failure and its fix are in this report. None indicates a product bug. The server log also showed one `Connection reset by peer` after `DONE-ALL` during shutdown. The transcript was complete.

The first `chapter create` attempt failed because I used `--name` instead of `--title`. The corrected command succeeded.

Live authentication, production data, real model responses, chat retry, book import (DOCX), and series shared codex entries were not tested. The fixture does not prove backend conformance. No usability recommendation is made from the fixture-only pass.

## Replay

From a checkout, set `TMPDIR` to an existing scratch directory and run:

```sh
GOFLAGS=-mod=readonly go build -o "$TMPDIR/prosie" .
python3 docs/exploratory-testing/evidence/2026-12-05/run.py "$TMPDIR/prosie"
```

The driver writes its transcript in its own evidence directory. Use a disposable checkout to preserve the published evidence. It exits 0 when the run reaches `DONE-ALL`. The synthetic server shuts down on normal exit. A forced process termination is outside that guarantee.
