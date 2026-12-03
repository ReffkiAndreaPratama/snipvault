# SnipVault

**Snippet manager** — CLI + web. Tag, search, git sync. Built on **[Gosta](https://github.com/ReffkiAndreaPratama/Gosta)** (Laravel-like Go framework). **Terpisah dari socialdl.**

## Install

```bash
git clone https://github.com/ReffkiAndreaPratama/snipvault.git
cd snipvault
go build .                       # produces ./snipvault
# or: go install ./...           # installs `snipvault`
# Go 1.22+. `Gosta` diambil dari github.com/ReffkiAndreaPratama/Gosta@master.
```

No external services. Data: JSON `~/.snipvault/snippets.json` (override `SNIPVAULT_HOME` / `SNIPVAULT_FILE`).

## CLI

```bash
snipvault add "title" --lang go --tags a,b --file snippet.go     # or --content C | stdin
snipvault list
snipvault show snip-0001
snipvault search query [--lang go] [--tag tag]
snipvault edit snip-0001 --title "new" --lang go --tags x,y --content "..."
snipvault delete snip-0001
snipvault tags
snipvault sync --remote https://github.com/you/snippets.git      # git init + add + commit + push
snipvault serve --port 8080                                      # web UI + API (Gosta)
snipvault version | help
```

Web API: `GET /`, `GET /api/snippets`, `GET /api/snippets/{id}`, `GET /api/search?q=&lang=&tag=`.

## `go run`

```bash
go run . list
go run . serve --port 8080
```

## Notes

- CLI `add` puts title first, flags after: `snipvault add TITLE --lang X --tags a,b --content C` (Go `flag` stops at first positional).
- `sync` shells out to `git`; provide your own remote + auth.
- `git push` in `sync` uses your existing git credentials.

## License

MIT.
