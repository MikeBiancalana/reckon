# Index and query

| ID | Claim | Status | Check |
|---|---|---|---|
| IDX-1 | The index is a cache: per device, rebuildable from the vault, never synced, never inside the vault. | built | TestCacheInsideVaultRejected, TestDBPathUnderCache |
| IDX-2 | Reading brings the index up to date first, so edits made in an editor or by Syncthing are always seen. | drift: `rk query` never refreshes, so it returns stale rows, and errors when no index exists (reckon-frsh) | TestTodoList_FreshnessAfterAdd, TestReconcileAddEditDelete |
| IDX-3 | Content hash decides whether a file changed. Modification time is only a shortcut. | built | TestReconcileMtimeFastPath |
| IDX-4 | `rk index` rebuilds everything from the vault. | built | — |
| IDX-5 | A schema version change triggers a rebuild. There are no index migrations. | built | TestSchemaVersionAutoRebuild |
| IDX-6 | Moving or renaming a file breaks no links to a node that has an ID. | built | TestReconcileRenameKeyedByULID |
| IDX-7 | `.git`, `.obsidian`, `.reckon`, `.stversions` and Syncthing conflict copies are ignored. | built | TestIgnoreGlobsAndConflictMarkers |
| IDX-8 | One unparsable file is reported and skipped. It never fails the whole index. | built | TestIgnoreGlobsAndConflictMarkers |
| IDX-9 | Duplicate IDs and duplicate aliases are reported to the user. | built | TestReconcileDuplicateULIDWarns, TestReconcileAliasCollisionWarns |
| QRY-1 | `rk query` runs SQL over public views: `nodes`, `edges`, `node_props`, `aliases`, `fts`, `fts_search`. Other tables are private. | built | TestQuery_CrossTypeGraphReadOnly |
| QRY-2 | `rk query` cannot change anything. | built | TestQuery_CrossTypeGraphReadOnly, TestValidateReadOnlySQL, TestOpenReadOnlyIndexRejectsWrites |
| QRY-3 | Output is node NDJSON by default, raw rows with `--raw`, and trimmed with `--fields`. | built | TestQuery_Raw_IdAndTitle |
| QRY-4 | Saved views are text files in the vault, run with `--view`. | built | — |
| QRY-5 | One graph spans every type, so one query can cross log, todos and notes. | built | TestQuery_CrossTypeGraphReadOnly |
