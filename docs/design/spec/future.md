# Not built yet

Before inventing something in these areas, follow the shape already decided.

| ID | Claim | Status | Check |
|---|---|---|---|
| FUT-1 | `rk promote` moves content between tools in one step: move keeps the ID, reference creates a new node with a `derived-from` edge. | unbuilt | — |
| FUT-2 | `rk import` reads node NDJSON and upserts by alias. An existing node keeps its ID. | unbuilt | — |
| FUT-3 | External feeds land as read-only `type: ticket` nodes in a tool-owned directory. A vanished item is marked, never deleted. | unbuilt | — |
| FUT-4 | `rk remind due` lists due reminders. Cron or the phone delivers them. | unbuilt | — |
| FUT-5 | `rk prime` prints a short orientation for agents, generated from the commands themselves. | unbuilt | — |
| FUT-6 | `rk lint` reports dangling links, alias and ID collisions, orphan notes and stale seedlings. | unbuilt | — |
| FUT-7 | `rk export --okf` writes a shareable bundle. The vault never changes to suit it. | unbuilt | — |
| FUT-8 | `inbox/` is a drop zone the index ignores. An agent drains it into notes (reckon-inbx). | unbuilt | — |
| FUT-9 | An MCP server is a thin wrapper over the same verbs (reckon-cxx1). | unbuilt | — |
| FUT-10 | A status board is saved queries plus a small renderer, never a hand-kept page. | unbuilt | — |
| FUT-11 | Summaries come from an external `rk-brief`, and are saved as nodes citing their sources (reckon-pvyl). | deferred | — |
| FUT-12 | Lifecycle hooks are local scripts, never synced. | deferred | — |
| FUT-13 | Sharing is a separate git repo under `circles/`. There is no per-note visibility, and reckon never manages permissions. | deferred | — |
| FUT-14 | A background file watcher. | deferred | — |
