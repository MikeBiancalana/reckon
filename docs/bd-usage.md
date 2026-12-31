# bd (beads) in this repo

`bd prime` prints the full command reference and the project's saved lessons. This page covers only
what is specific to this repo. Written against bd 1.0.4.

## How tickets travel

- `.beads/issues.jsonl` in git is the shared copy. There is no Dolt remote, and `bd sync` no longer
  exists.
- Every `bd` run first re-imports the **main checkout's** `issues.jsonl`, even from a worktree.
- `bd` exports to that same file a few seconds after a change. A second change made sooner can undo
  the first. Export explicitly after each change, or batch them: `bd close <a> <b>`.
- `main` takes pull requests only, so ticket changes travel in the PR that caused them.

`scripts/bd-to-branch <id>...` exports, then copies only the tickets you name into the current branch's
`issues.jsonl`, and refuses a copy older than `origin/main`'s. It also lists other tickets that differ,
which may be another agent's work. Name the tickets you created as well as the one you closed, then
commit the file.

When `issues.jsonl` conflicts on a merge, take `origin/main`'s and copy your tickets in again:

```bash
git show origin/main:.beads/issues.jsonl > .beads/issues.jsonl && scripts/bd-to-branch <id>...
```

## Bringing bd up to date

bd works from the main checkout, and its exports leave that checkout's `issues.jsonl` modified, so a
plain `git pull` there refuses. When every ticket change has been merged, run in the main checkout:

```bash
git fetch origin
git restore --staged --worktree .beads/issues.jsonl
git merge --ff-only origin/main
```

This **discards ticket changes that are not merged**, including other agents' claims. Until
reckon-xya9 is done, do not run it while another agent is working.

## Writing a ticket

Templates are in `.beads/templates/`. A good ticket states the problem, the spec claims it touches,
and acceptance criteria someone could check from outside the code.

- **Types:** `bug`, `feature`, `task`, `epic`, `chore`
- **Priorities:** 0 critical, 1 high, 2 medium (default), 3 low, 4 backlog
- **Found while working:** `bd create "..." --deps discovered-from:<id>`
- **Blocked:** `bd dep add <ticket> <blocker>`

Do not use `bd edit`; it opens an editor and hangs an agent.
