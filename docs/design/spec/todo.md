# Todos and today

A durable todo is one file, `todos/<ULID>.md`. Its first body line is the subject; the rest
is the body, like a git commit. Ephemeral todos are checkboxes in `todos/inbox.md`.

| ID | Claim | Status | Check |
|---|---|---|---|
| TODO-1 | Completing a todo changes `state:` in its own file. It is never copied or carried forward. | built | TestTodo_OpenToDoneClosesInPlace |
| TODO-2 | Ephemeral todos have no ID, dates or links. They are picked by position in the inbox. | built | TestTodo_EphemeralInboxLifecycle, TestTodoAdd_EphemeralRejectsDateFlags |
| TODO-3 | `scheduled` is the day you plan to do it. `deadline` is the day it is due. They are never merged. | built | — |
| TODO-4 | Both are calendar dates with no time zone, read in the user's local day. | drift: "today" and "tomorrow" are worked out in UTC (reckon-utcd) | — |
| TODO-5 | Every way of scheduling accepts relative days (`tomorrow`, `next-week`) and stores the resulting date. | drift: the `rk tui` date picker and the `rk todo add` form do not accept `next-week` | — |
| TODO-6 | Buckets such as Today or Someday are views over dates, never stored. | built | — |
| TODO-7 | `rk todo done` on a one-off todo writes no log entry. The todo's own file already records it, so an entry would duplicate it. | built | TestTodoDone_NonRecurring_NoDidEntry |
| TODO-8 | Completing a recurring todo logs an entry linked to it with a `did` edge, because its own file keeps no history. | built | TestTodo_RecurrenceAdvancesCursorAndLogsDid, TestTodoDone_Recurring_DidEntryWritten |
| TODO-9 | `rk today act x` logs the completion of any todo, unless given `--no-log`. | built | TestToday_ActCompletesInPlace, TestTodayAct_DoneEmitsDidEntry |
| REC-1 | Repeats use org syntax: `+1w` steps by one interval, `++1w` skips to the next future date, `.+3d` counts from completion. | built | TestAdvanceSchedule_Fixed, TestAdvanceSchedule_Skip, TestAdvanceSchedule_FromCompletion |
| REC-2 | Completing a recurring todo moves its `scheduled:` date and leaves it open. | built | TestTodo_RecurrenceAdvancesCursorAndLogsDid |
| REC-3 | Late completion that missed occurrences creates a separate item for the backlog. | built | TestTodoDone_Recurring_PileUpMaterializesOne |
| TDAY-1 | `rk today` shows what is overdue, scheduled for today, or pinned to today, and nothing else. | built | TestToday_AgendaSurfacesActionableOnly, TestToday_SurfacesPinned |
| TDAY-2 | You act on an item where you see it, with one key: pin, defer, deadline, priority, done, start, cancel. | built | TestToday_ActCompletesInPlace |
| TDAY-3 | Items from external systems are shown read-only, with a link to open them. | built | TestTodayAct_ExternalRowRejected, TestTodayOpen_ExternalRowExposesURL |
| TDAY-4 | An agent may propose a plan for the day. Only the user's acceptance changes anything. | unbuilt | — |
