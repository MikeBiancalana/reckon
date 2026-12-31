# Exit codes

| Code | Meaning | Status |
|---|---|---|
| 0 | Success | in use |
| 1 | Any failure | in use |
| 2 | Usage error | constant declared in `internal/cli/root.go`, not returned yet |
| 3 | Not found | constant declared in `internal/cli/root.go`, not returned yet |

So a script can rely on zero or non-zero, and nothing finer. Error text goes to stderr; with `--json`
or `--ndjson`, stdout holds only data.

```bash
if rk note show "$slug" --json > note.json; then
  jq -r .title note.json
fi
```

`rk foo` hands over to an external `rk-foo` entirely, so its exit code is the one you get.
