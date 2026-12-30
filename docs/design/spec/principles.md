# Principles

These settle close calls. Most are judgments that no test can guard, so they are marked
`principle`.

| ID | Claim | Status | Check |
|---|---|---|---|
| PRIN-1 | Plain-text markdown in the vault is the only truth. Everything else can be deleted and rebuilt from it. | drift: checklists live in SQLite (reckon-fnqs.13) | — |
| PRIN-2 | Log entries, todos and notes are different types with different lifecycles. One never stands in for another; they connect by links. | built | TestDailyDriver_EndToEnd |
| PRIN-3 | Something gets an address only if you would link to it, query it alone, or want its history. | principle | — |
| PRIN-4 | Items that are many, cheap and short-lived share a file. Items that are durable or linked get their own. | principle | — |
| PRIN-5 | Tools are opinionated about where things go, so the user never faces a blank canvas. | principle | — |
| PRIN-6 | The core contains no AI model. Deterministic work is a verb; judgment belongs to an agent calling verbs. | principle | — |
| PRIN-7 | Agents, the CLI and TUIs are equal clients of the same verbs. None gets a private path to the data. | principle | — |
| PRIN-8 | Prefer an existing format or tool over inventing one, and stay usable by its original tools (Obsidian, git). | drift: some titles are written as invalid YAML (reckon-4u6q) | — |
| PRIN-9 | State lives in a labelled field, never inferred from prose or log history. | built | TestTodoDone_Recurring_CursorSurvivesRebuild |
| PRIN-10 | Nothing needs a daemon. Work happens when `rk` runs, or when cron runs it. | principle | — |
| PRIN-11 | Reckon never writes to external systems such as Jira, and never special-cases a company's ticket format. | principle | — |
| PRIN-12 | Git is the history and undo. There is no event log. | principle | — |
