# CLI, TUI and extensions

| ID | Claim | Status | Check |
|---|---|---|---|
| CLI-1 | One binary, `rk`, holds every built-in tool. | built | — |
| CLI-2 | An unknown subcommand `rk foo` runs `rk-foo` from PATH. Work-specific and experimental tools live there. | built | TestFindExternal_Found |
| CLI-3 | Each tool is its own package, and tools share only nodes and the index. | drift: most tools live together in `internal/cli` (untracked) | — |
| CLI-4 | Data verbs offer structured output (`--json` or `--ndjson`), and stdout then holds nothing else. | built | TestQuiet_JSONStdoutIntact |
| CLI-5 | Resource verbs are the same everywhere: `add`, `list`, `show`, `edit`, `delete`. | built | — |
| CLI-6 | A refused command changes nothing. | built | TestTodoCommands_RejectAmbiguousAliasWithoutMutating, TestNoteEdit_RejectsNoChangesAndInvalidStageWithoutWriting |
| CLI-9 | Errors and help tell the caller what to do next. | drift: many errors, such as "not found", only state the failure (untracked) | — |
| CLI-7 | Prompts open only on a real terminal, and `--no-input` disables them. Scripts and agents never hang on one. | built | TestPrompts_NeverOpenOnDevNull |
| CLI-8 | A normal run prints no log lines. | built | TestBaseline_SuppressesInitLog |
| TUI-1 | A TUI is a small interactive view for one verb, and writes through the same code as the plain command. | built | TestMakeMarkDoneFunc_EphemeralPersists |
| TUI-2 | Everything a TUI draws fits the terminal, at common sizes such as 80x24 and 120x40 and after a resize. | drift: `rk tui`, the `rk todo list` browser and the checklist runner fit, but the prompts of `rk add`, `rk todo add` and `rk note add` ignore the terminal's size, and lose rows and columns in a small one such as 40x8 (untracked) | TestTUIView_FitsTerminal, TestTUIView_FitsAfterResize, TestTUIView_FitsWithPromptOpen, TestTUIView_TooSmall, TestListView_FitsWhileMoving, TestListView_Resize, TestListView_CutsLongLines, TestChecklistRunner_LastFrameFits |
| TUI-3 | The keys that work right now are visible on screen. | drift: in `rk tui` the log and notes panes show their key help uncut, but leave out keys such as `n` and `tab`, and the agenda and todos panes and the note links view show none (untracked) | TestTUIView_LogKeyHelp, TestTUIView_NotesKeyHelp |
| TUI-4 | Full-screen `rk tui` is on hold in favour of the small ones. | principle | — |
