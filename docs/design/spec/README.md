# Reckon design spec

What reckon is supposed to be, as short numbered claims. Read this file, then only the
files for the area you are changing.

| File | Read it when you touch |
|---|---|
| [principles.md](principles.md) | anything; these decide the close calls |
| [node.md](node.md) | file format, parsing, identity, writes to truth files |
| [index.md](index.md) | the SQLite index, freshness, `rk query` |
| [links.md](links.md) | wikilinks, aliases, rename, dangling links |
| [log.md](log.md) | `rk add`, day files |
| [todo.md](todo.md) | `rk todo`, `rk today`, scheduling, recurrence |
| [note.md](note.md) | `rk note`, note conventions |
| [checklist.md](checklist.md) | `rk checklist` |
| [surfaces.md](surfaces.md) | CLI contract, TUIs, extensions |
| [future.md](future.md) | anything not built yet; check here before inventing it |

## Vocabulary

Use these words, in code and prose, for these things only.

| Term | Meaning |
|---|---|
| **vault** | The directory of markdown files that holds the user's data |
| **file** | Unit of storage. Holds one or more nodes |
| **node** | Unit of address: has an ID, can be linked to and queried alone |
| **group file** | A file holding many nodes or items: a log day, the ephemeral inbox |
| **ULID** | A node's permanent identity |
| **alias** | A human-readable name that resolves to a node. Never identity |
| **prop** | A frontmatter key other than the reserved ones |
| **edge** | A typed, directed link between nodes |
| **dangling** | An edge whose target does not exist yet. Legal |
| **durable / ephemeral** | Durable todos are nodes. Ephemeral ones have no ID and no history |
| **cursor** | A recurring todo's stored `scheduled:` date |
| **truth file** | A vault markdown file. The index is never one |

## Reading a claim

| Status | Meaning |
|---|---|
| `built` | The code does this |
| `principle` | A judgment to apply. Nothing to implement |
| `drift` | The code does something else. The claim is still the design |
| `unbuilt` | Decided, not implemented |
| `deferred` | Deliberately not wanted yet. Do not build without the owner's say-so |

**Check** names the tests that would fail if the claim broke. Tests in `tests/acceptance`
drive the real binary and are the stronger evidence. `—` means nothing guards the claim.

## Changing the design

- A ticket cites the claims it implements or changes.
- Code that makes a claim true updates its status and check in the same PR.
- Changing what a claim *says* is a design decision, and belongs to the owner.
- IDs are permanent. Never renumber or reuse one; mark a dead claim `retired`.
- When code and claim disagree, mark `drift`. Do not reword the claim to match the code.

`go test ./docs/design/spec/` checks the format and that every named test exists. Add `-v`
for coverage per area.

Reasoning and rejected alternatives live in [composable-redesign.md](../composable-redesign.md)
and [km-architecture-proposal.md](../km-architecture-proposal.md). If they disagree with this
spec, the spec wins.
