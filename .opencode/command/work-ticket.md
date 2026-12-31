---
description: Work on a ready ticket from start to PR
agent: build
---

Check for tickets that are ready using `bd ready`. Pick an available ticket (atomically claim it with `bd update <id> --claim`), refine its description if needed for clarity.

Create a new worktree for the ticket under `~/repos/reckon/.worktrees` and create a corresponding feature branch, then switch to the worktree to work in isolation.

Use the Build agent to implement the feature. Commit progress incrementally with clear, concise commit messages following the repository's style. After each significant commit, have the code-reviewer agent review the code changes, addressing any issues or suggestions until satisfied.

Once complete, push the branch and create a PR using `fj pr create --base main --body-file <file> "Title"`. Squash and merge the PR using `fj pr merge <number> --method squash --delete` once CI is green. Clean up the worktree. Close the ticket inside the PR, before merging: `bd close <id>`, then `scripts/bd-to-branch <id>`, then commit `.beads/issues.jsonl`.

If no ready tickets, inform the user.
