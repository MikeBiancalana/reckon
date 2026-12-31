# Agent Guidelines for Reckon

## What Reckon is

A set of **UNIX-composable personal-knowledge tools** (log, todo, note, checklist) over plain
markdown and git, with a derived SQLite property-graph index. Go, one `rk` binary (Cobra), Bubble
Tea for the interactive views.

**Authoritative design: [`docs/design/spec/`](docs/design/spec/README.md).** Short numbered claims,
each with its status and the test that guards it. Read its README, then only the files for the area
you are changing. Cite claim IDs in tickets and PRs.
[`docs/design/INDEX.md`](docs/design/INDEX.md) maps every other design doc.

**Core principles:**
- Plain-text markdown files are truth. The SQLite index is derived, disposable, per-device, never synced.
- Everything is a **node**: inline ULID identity, `type` as a property, frontmatter props,
  Obsidian-flavored wikilinks. A file holds 1..N nodes. Byte-preserving round-trip through
  `internal/node` is a **gated invariant**.
- A todo's body follows a git-commit shape: first non-empty line is the title, the rest is the body.
  A note uses an explicit `title` prop instead.
- Log entries, todos and notes stay separate types with separate lifecycles.
- Agent-first verbs: structured `--json`/`--ndjson` output, read-only `rk query`, writes only
  through validating verbs.
- The core contains no AI model.

## What is live

`go test -v ./docs/design/spec/` reports what is built, what has drifted and what is unbuilt.
`bd ready` lists open work. Trust those over prose.

| Package | Role |
|---|---|
| `internal/cli` | Every command |
| `internal/node` | Parse, serialize and edit nodes |
| `internal/index` | The SQLite index |
| `internal/tui/components` | Prompts, pickers and panes |
| `internal/config`, `output`, `logger`, `models` | Shared support |
| `internal/checklist`, `internal/storage` | Checklists, still in SQLite (reckon-fnqs.13) |

When code contradicts the spec, the spec wins.

## Build and test

```bash
go build -o rk ./cmd/rk
go test ./...
scripts/gate      # everything CI checks
```

CI runs `scripts/gate` on every pull request. Prefer an acceptance test, which drives the real
binary, for anything a user can see. More in [docs/TESTING.md](docs/TESTING.md).

To try `rk` by hand without touching real data, set `RECKON_VAULT`, `RECKON_CACHE` **and**
`RECKON_DATA_DIR` to temporary directories. Checklists ignore the first two.

## Working a ticket

All task tracking is in **bd (beads)**: no markdown TODO lists, no forge issues. `bd prime` prints the
command reference, and [docs/bd-usage.md](docs/bd-usage.md) has what is specific to this repo.

`main` takes pull requests only, and only when CI is green. The repo lives on Forgejo; use `fj`, not
`gh`. GitHub holds a copy that may lag behind, so never merge or push there.

1. **Claim:** `bd ready`, `bd show <id>`, `bd update <id> --claim`.
2. **Branch:** one short-lived branch per ticket, from an up-to-date `origin/main`. Use a worktree
   under `.worktrees/` when anything else is running in the repo.
   ```bash
   git fetch origin && git worktree add -b <id> .worktrees/<id> origin/main
   ```
3. **Work:** tests with the change. When code makes a spec claim true, update its status in the same
   PR. File what you discover: `bd create "..." --deps discovered-from:<id>`.
4. **Close inside the PR:** `main` cannot be pushed to afterwards, so the branch carries the ticket's
   closure. Then commit `.beads/issues.jsonl` with the work.
   ```bash
   bd close <id> --reason "..." && scripts/bd-to-branch <id>
   ```
5. **Push and open the PR:** stage files by name, run the gate, then:
   ```bash
   git push -u origin <id>
   fj pr create --base main --body-file <file> "Title (<id>)"
   ```
6. **Merge when green:** `fj pr merge <n> --method squash --delete`. **Never force a merge.** An
   administrator's force merge ignores branch protection.
7. **Clean up:** `git worktree remove .worktrees/<id>`, `git branch -D <id>`.

Work is not done until it is pushed. Before pushing again to a branch, check that its PR is still
open; pushing to a merged branch brings the deleted branch back.

### Tickets for the loop

An unattended loop on another machine works tickets labelled `loop`, one at a time, highest priority
first. It follows the steps above except that its driver handles git, bd and the PR. It sees only
what is on `main`, so a new or changed ticket reaches it by pull request
(`bd update <id> --add-label loop && scripts/bd-to-branch <id>`).

Label a ticket only when its acceptance criteria can be checked by running something, and nothing in
it waits on a person. A branch named after the ticket means it is taken, so check
`git ls-remote origin <id>` before starting one yourself. A PR titled `WIP: Blocked` holds what the
loop tried and why it stopped; to have it try again, close that PR and delete the branch.

When a bug turns out to come from an earlier ticket's change, link it with
`--deps caused-by:<id>`. The loop's quality is measured by those links.

## Code style

- `gofmt`. Imports: stdlib, third-party, internal, with a blank line between groups.
- Return errors, wrapped with context: `fmt.Errorf("todo edit: read %s: %w", path, err)`. No
  `os.Exit` in library code.
- Document exported identifiers. Comments state constraints the code cannot show, never ticket IDs or
  review history.
- No new package-level state. Read flags through Cobra where you can.

**Bubble Tea closures:** capture values before returning a `tea.Cmd`, because the model may change
before it runs. See [docs/ASYNC_PATTERNS.md](docs/ASYNC_PATTERNS.md).

```go
ref := m.selectedRef // capture first
return func() tea.Msg { return doneMsg{err: markDone(ref)} }
```

## Guides

- [internal/cli/AGENTS.md](internal/cli/AGENTS.md): adding or changing commands
- [internal/node/AGENTS.md](internal/node/AGENTS.md): file format and safe edits
- [internal/index/AGENTS.md](internal/index/AGENTS.md): index schema and freshness
- [docs/REVIEW_PATTERNS.md](docs/REVIEW_PATTERNS.md): mistakes past reviews caught
