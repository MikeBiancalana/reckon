# Testing

Test behaviour, not implementation. A test should still pass after a refactor that changes nothing a
user can see.

## Which kind

| Kind | Where | Use it for |
|---|---|---|
| **Acceptance** | `tests/acceptance` | Anything a user or script can see. Drives the real `rk` binary against a throwaway vault and checks files on disk or `--json` output. Prefer this. |
| **Unit** | `*_test.go` beside the code | Parsing, edge cases and errors that are slow or awkward to reach through the binary |
| **Fuzz** | `internal/node` | Byte-preserving round trips |
| **Spec** | `docs/design/spec` | That the design claims are well formed and the tests they name exist |

One acceptance test per workflow, not per flag. See
[tests/acceptance/README.md](../tests/acceptance/README.md).

## Running

```bash
go test ./...                                        # unit and spec
go test -tags acceptance ./tests/acceptance/...      # acceptance
go test -run TestName ./internal/node/               # one test
go test -fuzz FuzzRoundTripIdentity ./internal/node/ # fuzz until stopped
go test -v ./docs/design/spec/                       # what is built, drifted, unbuilt
```

## Writing one

- See it fail first, for the reason you expect. For a bug, reproduce it before fixing it.
- Give each test its own vault: `newVault(t)` in acceptance tests, `t.TempDir()` with `RECKON_VAULT`,
  `RECKON_CACHE` and `RECKON_DATA_DIR` in unit tests. Never read or write the real ones.
- Use table-driven cases with `t.Run` when inputs vary and the check does not.
- No sleeps, no network, no dependence on order. Tests that need the date set `todoNow` or pass
  `--date`.
- When a test guards a spec claim, name it in that claim's Check column.

TUI components are tested by sending messages to the model and checking `View()`. For layout, render the
whole assembled view and count its rows and columns, as `internal/cli/tui_view_test.go` does for `rk tui`.
Nothing yet checks layout in a real terminal, so also look at layout changes by hand at 80x24 and 120x40.

## CI

`.forgejo/workflows/ci.yml` runs vet, build, unit and acceptance tests on every pull request. `main`
accepts a pull request only when that run is green.
