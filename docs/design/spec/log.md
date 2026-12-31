# Log

One file per day, `log/YYYY-MM-DD.md`: a day node followed by entries.

```markdown
## 14:05 · mike
id:: 01J9Z3K7Q2W8XR4M6N0V5BYHED
Shipped the thing.
```

| ID | Claim | Status | Check |
|---|---|---|---|
| LOG-1 | `rk add` appends a timestamped, authored entry with its own ID to the day file, creating the file if needed. | built | TestCapture_DayFileAuthoredAndBackfilled |
| LOG-2 | `--at` and `--date` backfill an entry at an earlier time. | built | TestCapture_DayFileAuthoredAndBackfilled |
| LOG-3 | An entry belongs to the user's local calendar day. | drift: days are split in UTC (reckon-utcd) | — |
| LOG-4 | Appending preserves everything already in the file, including hand-written text. | built | TestAddCmd_AppendToHandAuthoredDayFilePreservesBytes |
| LOG-5 | Day files merge by union in git, so concurrent appends never conflict. No other file type does. | built | TestGitattributes_ScopedToLogOnly |
| LOG-6 | The log may record that a todo was completed. It never holds the todo's state. | built | TestToday_ActCompletesInPlace |
| LOG-7 | A `## ` line inside a code fence does not start a new entry. | drift: it does (internal/node/AGENTS.md, EC-9) | — |
