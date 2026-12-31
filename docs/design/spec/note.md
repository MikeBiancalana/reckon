# Notes

One file per note, `notes/<slug>.md`, or in a subdirectory of `notes/`.

| ID | Claim | Status | Check |
|---|---|---|---|
| NOTE-1 | The filename is a slug of the title, and the slug is also an alias. | built | TestNote_CreateConventions |
| NOTE-2 | `title` and `description` are explicit props. A missing description is allowed but discouraged. | built | TestNote_CreateConventions |
| NOTE-3 | Notes store no last-modified field, because a stored one goes stale. | built | TestNote_CreateConventions |
| NOTE-4 | `stage` is optional: `seedling`, `budding` or `evergreen`. Anything else is refused. | built | TestNote_CreateConventions, TestNoteAdd_InvalidStageRejected |
| NOTE-5 | `rk note index` generates `index.md` catalogs under `notes/`, with the same output each run. | drift: it can write outside `notes/` (reckon-nidx) | TestNote_IndexDeterministicAndOwnershipSafe |
| NOTE-6 | Generated files carry a marker. A hand-written file is never overwritten. | built | TestNote_IndexDeterministicAndOwnershipSafe, TestNoteIndex_SkipsHandAuthored |
| NOTE-7 | `rk note show` lists forward links and backlinks. | built | TestNote_DanglingLinkResolvesAndBacklinks |
