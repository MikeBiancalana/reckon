# Nodes and files

A node is markdown with frontmatter:

```markdown
---
id: 01J9Z3K7Q2W8XR4M6N0V5BYHED
type: todo
time: 2026-06-19T09:14:03-05:00
author: mike
aliases: [buy-milk]
state: open
---
Buy milk for the week. See [[grocery-plan]] for brands.
```

As data, one node is one NDJSON line: `ulid`, `type`, `time`, `author`, `body`, `aliases`,
`props`, `fragments`, `links`, plus parser-derived `loc` and `v`.

| ID | Claim | Status | Check |
|---|---|---|---|
| NODE-1 | A node's identity is the ULID in its text (`id:`, or `id::` inside a group file). Path and filename are never identity. | built | TestReconcileRenameKeyedByULID |
| NODE-2 | Type is a prop. It never appears in the ID, so a node can change type without breaking links. | built | — |
| NODE-3 | Parsing then serializing a file returns the same bytes. | built | TestRoundTripIdentity, FuzzRoundTripIdentity |
| NODE-4 | A tool edits only the bytes of the field it owns. All other bytes survive, including text it does not understand. | built | TestTodoDone_Recurring_ByteExtraContentPreserved, TestTodayAct_DeferWritesScheduledSpanLocal |
| NODE-5 | An edit the parser cannot make safely is refused, and the file is left as it was. | drift: some multi-line values slip through (reckon-octc, reckon-0167) | TestUpsertField_GuardRoundTripCorpus |
| NODE-6 | New nodes are written by one shared renderer, and its output round-trips. | built | TestCreateRoundTrip, TestNewNodeMintsAndRoundTrips |
| NODE-7 | Only tools that create nodes mint IDs. Indexing never writes to a truth file. | built | — |
| NODE-8 | `rk adopt` stamps an ID into files that lack one. It is explicit, idempotent, and changes no other bytes. | built | TestAdoptCmd_IdempotentAcrossTwoRuns, TestAdoptCmd_StampsMissingIDIntoExistingBlock |
| NODE-9 | A node stores only forward facts. Backlinks, counts and last-modified are derived, never written to the file. | built | TestNote_DanglingLinkResolvesAndBacklinks |
| NODE-10 | Every node a tool creates records its author. | drift: day nodes have none | TestResolveAuthor_PrecedenceChain |
| NODE-11 | A file with git conflict markers is refused, never half-parsed. | built | TestConflictMarkersRefused |
| NODE-12 | Frontmatter is a small documented subset, not YAML. Unsupported shapes are preserved but not interpreted. | drift: quoted aliases keep their quotes and fail to resolve (reckon-fmqt) | TestBlockScalarAliases |
| NODE-13 | A block inside a node is addressed by a written anchor (`^id`), never by its position. Reckon adds no anchors on its own. | built | — |
