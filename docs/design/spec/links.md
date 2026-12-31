# Links and aliases

| ID | Claim | Status | Check |
|---|---|---|---|
| LINK-1 | Link syntax is Obsidian's: `[[target]]`, `[[target\|label]]`, `[[target#Heading]]`, `[[target#^block]]`, `![[embed]]`. | built | — |
| LINK-2 | A link in the body is a `references` edge. Typed edges come from frontmatter props holding links. | built | — |
| LINK-3 | A dependency is authored as `depends:` and becomes a `depends-on` edge. | drift: the code reads and writes `depends-on:` (reckon-1nbi) | — |
| LINK-4 | Links inside code spans and fences are ignored. | built | TestStructuredViewIgnoresFences |
| LINK-5 | A body `#tag` becomes a value of the node's `tags` prop. | drift: body tags are not indexed (untracked) | — |
| LINK-6 | Links resolve by ID or alias when read. Reckon never rewrites `[[alias]]` to an ID in the file. | built | — |
| LINK-7 | A link to something that does not exist is legal, can be queried, and resolves by itself once the target appears. | built | TestNote_DanglingLinkResolvesAndBacklinks, TestTodoDependsOn_DanglingResolvesLater |
| LINK-8 | Renaming keeps the old alias, so old links still work and no other file changes. | built | TestNote_RenameRetainsRedirect |
| LINK-9 | Aliases share one vault-wide namespace, and match regardless of case. | drift: matching is case-sensitive (reckon-acol) | — |
| LINK-10 | Reckon refuses to create a colliding note alias. One made by hand is reported, not fatal. | built | TestNoteAdd_DuplicateSlugRejected, TestNoteRename_NewSlugCollisionRejected, TestReconcileAliasCollisionWarns |
| LINK-11 | A ref that matches several nodes is refused, and an empty ref matches nothing. | built | TestTodoCommands_RejectAmbiguousAliasWithoutMutating, TestNoteCommands_RejectAmbiguousAliasWithoutMutating, TestFindDurableTodoByRefOrAlias_EmptyRefNeverMatches |
| LINK-12 | An embed is a `references` edge marked as an embed. | drift: the mark is not recorded (untracked) | — |
