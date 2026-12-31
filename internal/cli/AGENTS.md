# CLI Subsystem Guide

## Overview

The CLI is built with [Cobra](https://github.com/spf13/cobra), providing the log, todo, note, checklist and query verbs.

**Key files:**
- `root.go` - Root command and initialization
- `todo.go` - Durable and ephemeral todo commands
- `note.go`, `note_v1.go` - Note commands
- `checklist.go` - Checklist template and run commands
- `add.go` - Top-level log capture
- `query.go` - Read-only SQL queries over the derived index
- `today.go` - Today's agenda and todo actuation

## Command Structure

### Command Verb Convention

The composable v1 surface uses **add, list, show, edit, delete** for CRUD,
plus domain-specific verbs where they describe the operation more clearly:

- `todo`: add, list, show, edit, delete, done
- `note`: add, list, show, edit, delete, rename, index
- `checklist`: add, list, show, edit, delete, start, check, status, reset, abandon, run
- Top-level `add`: log capture

`note create` and `checklist create` remain only as hidden deprecated
compatibility aliases. They warn on stderr and delegate to `add`; help and new
documentation use `add` exclusively. `reckon-hy8c` tracks removing those aliases
in a future breaking release.

## Writing a command

Copy a nearby verb rather than starting from a template. What they share:

- **`RunE`, returning errors.** Never call `os.Exit`. Prefix messages with the verb and say what to
  do next: `todo edit: nothing to change; pass --deadline, --scheduled, ...`.
- **`Args:`** with a Cobra validator, not an index into `args`.
- **Paths** come from `config.LoadWithOverrides(vaultFlag, "")`. Resolving them creates nothing.
- **Output** goes through `internal/output`: build a result struct with a `Pretty` method, pick the
  mode with `output.ModeFromFlags`, and print once. In JSON mode stdout holds nothing else. Warnings
  go to stderr.
- **`--quiet`** drops human-readable success lines, never errors or JSON.
- **Prompts** run through `components.RunPrompt` or `Wizard.Run`. Both refuse to open without a real
  terminal or when `--no-input` is set, so scripts never hang.
- **Writes** go through `internal/node`'s surgical edits. Never rebuild a file from a parsed model.
- **References** (ULID, alias, slug) go through the shared resolvers, which refuse an empty or
  ambiguous one.

Register new top-level commands in `root.go`.

### Flags and in-process tests

`RootCmd` is one shared object, so tests that run several commands in a process can leak flag values
from one to the next. Commands with flag variables have a `resetXFlags` helper, deferred in `RunE`;
extend it when you add a flag. New flags should use `cmd.Flags().GetString(...)` instead of another
package variable.

### Global flags

`--date`, `--vault`, `--json`, `--ndjson`, `--quiet`, `--no-input`, `--log-level` (default WARN) and
`--log-file` are defined in `root.go`.

## Testing

- `*_test.go` here runs commands in-process against a temporary vault.
- `tests/acceptance` runs the real binary. Add a test there for each new workflow.

## Exit codes

Every failure exits 1 today. The constants for 2 (usage) and 3 (not found) are declared but unused;
see `docs/exit-codes.md`.
