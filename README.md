# hunch

A zsh helper that guesses the command you are about to type. Type `npm r`,
and hunch offers `npm run dev`, `npm run start` and whatever else you have
run that starts that way.

## Status

Early. Today it reads your zsh history and prints the commands that match
a prefix, most recent first.

```sh
go install github.com/efeDaniels/hunch@latest
hunch suggest npm r
```

Flags for `suggest`:

- `-n N`: show at most N suggestions (default 10)
- `-history FILE`: read this file, not `$HISTFILE` / `~/.zsh_history`

## Roadmap

- [x] Parse zsh history (plain, extended and multi-line entries)
- [x] Print matches for a prefix
- [ ] Rank by frequency and recency
- [ ] Prefer commands run in the current directory
- [ ] Suggest `package.json` scripts
- [ ] Interactive picker
- [ ] zsh keybinding
- [ ] More sources: Makefile targets, git branches, docker containers
- [ ] Config file

## Development

```sh
go test ./...
```
