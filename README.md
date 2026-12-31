# Reckon

Plain-text tools for keeping track of your days: a log, todos, notes and checklists, in one `rk`
command.

Your data is a folder of markdown files that you can read, edit, search and put in git. Obsidian can
open it too. Reckon builds a SQLite index from those files to answer questions quickly, and can
rebuild it at any time.

Reckon is a personal project and still changing. The design is written down as
[short, numbered claims](docs/design/spec/README.md).

## Install

Requires Go 1.25.5 or later.

```bash
git clone https://github.com/MikeBiancalana/reckon.git
cd reckon
go build -o rk ./cmd/rk
```

Then move `rk` somewhere on your PATH.

## Use

```bash
rk add "Paired on the parser"            # a timestamped entry in today's log
rk todo add "Renew passport" --deadline 2027-03-01
rk today                                 # overdue, scheduled for today, and pinned
rk todo list
rk todo done <id>
rk note add "How the index works"
rk note show how-the-index-works         # fields, links and backlinks
rk checklist run <name>                  # step through a reusable checklist
```

`rk <command> --help` describes each command. In a terminal, several commands open a small prompt
when you leave out the details. `--no-input` turns prompts off.

### Links

Write `[[a-note]]` in any log entry, todo or note. Reckon indexes the link in both directions, and a
link to something that does not exist yet starts working when you create it.

### Queries and scripts

Most commands take `--json` or `--ndjson`. For anything else, there is read-only SQL:

```bash
rk query --raw "SELECT id, type FROM nodes LIMIT 5"
```

Any program on your PATH named `rk-foo` runs as `rk foo`.

## Where things live

| What | Default | Override |
|---|---|---|
| Your files (the vault) | `~/reckon` | `--vault` or `RECKON_VAULT` |
| The index, safe to delete | `~/.cache/reckon` | `RECKON_CACHE` |
| Checklists | `~/.reckon/reckon.db` | `RECKON_DATA_DIR` |

Checklists are the exception to plain text: for now they live only in that database, so git does not
back them up.

## Contributing

Start with [AGENTS.md](AGENTS.md). It is written for coding agents, and works for people too.

## License

MIT. See [LICENSE](LICENSE).
