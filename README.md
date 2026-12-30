# hunch

A zsh helper that guesses the command you are about to type. Type `npm r`,
and hunch offers `npm run dev`, `npm run start` and whatever else you have
run that starts that way.

## Status

Early. Today it reads your zsh history and prints the commands that match
a prefix, the ones you run often, lately and in the current directory first.

```sh
go install github.com/efeDaniels/hunch@latest
hunch suggest npm r
```

Flags for `suggest`:

- `-n N`: show at most N suggestions (default 10)
- `-history FILE`: read this file, not `$HISTFILE` / `~/.zsh_history`

zsh does not keep track of where you ran a command. To let hunch do that, add
this to your `~/.zshrc`, below the line that puts `hunch` on your `PATH`, and
open a new terminal:

```sh
eval "$(hunch init zsh)"
```

## Ranking

Every time you ran a command counts towards its place in the list, and a run
counts half as much for each week that has passed since. So the command you
use every day beats the one you typed once a minute ago, and last month's
favourite drops away when you stop using it.

A run in the directory you are in counts ten times. So `npm r` offers what you
run in this project before what you run all day in another one. This works for
commands you run after adding the line above.

If your history has no timestamps (zsh keeps them if you turn on
`EXTENDED_HISTORY`), hunch goes by the order of the commands and takes 100 of
them as a day. If zsh drops repeated commands (`HIST_IGNORE_ALL_DUPS` or
`HIST_SAVE_NO_DUPS`), only runs in the current directory can be counted, and
the rest of the list is most recent first.

The directories are kept in `~/.local/share/hunch/dirs` (or under
`$XDG_DATA_HOME`), on your machine only. hunch writes a hash of each command
there, not the command itself, and only suggests what is in your zsh history.

## Roadmap

- [x] Parse zsh history (plain, extended and multi-line entries)
- [x] Print matches for a prefix
- [x] Rank by frequency and recency
- [x] Prefer commands run in the current directory
- [ ] Suggest `package.json` scripts
- [ ] Interactive picker
- [ ] zsh keybinding
- [ ] More sources: Makefile targets, git branches, docker containers
- [ ] Config file

## Development

```sh
go test ./...
```
