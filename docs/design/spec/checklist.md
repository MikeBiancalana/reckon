# Checklists

| ID | Claim | Status | Check |
|---|---|---|---|
| CHK-1 | A template is a reusable definition. Starting it creates a run with its own state. | built | — |
| CHK-2 | Editing a template does not change runs already started. | built | TestChecklistEdit_RenameReplaceItemsAndPreserveRunSnapshot |
| CHK-3 | Templates and runs are vault files, one each, like every other node. | drift: both live in SQLite (reckon-fnqs.13) | — |
| CHK-4 | A run is a node, so it can be linked and queried. Its items are not. | drift: follows from CHK-3 (reckon-fnqs.13) | — |
