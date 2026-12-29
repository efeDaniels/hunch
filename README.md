# hunch

A zsh helper that guesses the command you are about to type. Type `npm r`,
and hunch offers `npm run dev`, `npm run start` and whatever else you have
run that starts that way.

## Status

Early. Today it reads your zsh history and prints the commands that match
a prefix, the ones you run often and lately first.

```sh
go install github.com/efeDaniels/hunch@latest
hunch suggest npm r
```

Flags for `suggest`:

- `-n N`: show at most N suggestions (default 10)
- `-history FILE`: read this file, not `$HISTFILE` / `~/.zsh_history`

## Ranking

Every time you ran a command counts towards its place in the list, and a run
counts half as much for each week that has passed since. So the command you
use every day beats the one you typed once a minute ago, and last month's
favourite drops away when you stop using it.

If your history has no timestamps (zsh writes them with `EXTENDED_HISTORY` or
`SHARE_HISTORY`), hunch goes by the order of the commands and takes 100 of
them as a day. If zsh drops repeated commands (`HIST_IGNORE_ALL_DUPS` or
`HIST_SAVE_NO_DUPS`), there is nothing to count, and the list is most recent
first.

## Roadmap

- [x] Parse zsh history (plain, extended and multi-line entries)
- [x] Print matches for a prefix
- [x] Rank by frequency and recency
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
