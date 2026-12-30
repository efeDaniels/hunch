// Command hunch suggests the shell command you are about to type.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/efeDaniels/hunch/internal/dirlog"
	"github.com/efeDaniels/hunch/internal/history"
)

const usage = `hunch suggests the command you are about to type.

Usage:
  hunch suggest [-n N] [-history FILE] <what you typed so far>
  hunch init zsh    print the zsh code that lets hunch prefer commands you ran
                    in the current directory

Examples:
  hunch suggest npm r
  eval "$(hunch init zsh)"    (in ~/.zshrc)
`

// zshHook tells hunch about each command just before zsh runs it. The command
// goes in on standard input, because arguments show up in ps, and in the
// background, so that zsh does not wait. The subshell keeps zsh from
// announcing the background job.
const zshHook = `_hunch_record() {
  [[ -z $1 || ( -o hist_ignore_space && $1 == ' '* ) ]] && return
  ( { print -rn -- "$1" | command hunch record } &>/dev/null & )
}
autoload -Uz add-zsh-hook
add-zsh-hook preexec _hunch_record
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "suggest":
		err = suggest(os.Args[2:])
	case "init":
		err = initShell(os.Args[2:])
	case "record": // called by zshHook, so not in the usage
		err = record(os.Stdin)
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "hunch: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hunch:", err)
		os.Exit(1)
	}
}

func initShell(args []string) error {
	if len(args) != 1 || args[0] != "zsh" {
		return fmt.Errorf("name your shell: hunch init zsh")
	}
	fmt.Print(zshHook)
	return nil
}

// record notes that the command read from r is run in the current directory.
func record(r io.Reader) error {
	cmd, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	path, err := dirlog.DefaultPath()
	if err != nil {
		return err
	}
	return dirlog.Record(path, dir, string(cmd), time.Now())
}

// runsHere returns what was run in the current directory. If that directory is
// gone there is nothing to prefer.
func runsHere() (dirlog.Runs, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, nil
	}
	path, err := dirlog.DefaultPath()
	if err != nil {
		return nil, err
	}
	return dirlog.Load(path, dir)
}

func suggest(args []string) error {
	fs := flag.NewFlagSet("suggest", flag.ContinueOnError)
	limit := fs.Int("n", 10, "maximum number of suggestions")
	path := fs.String("history", "", "history file (default $HISTFILE or ~/.zsh_history)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	prefix := strings.Join(fs.Args(), " ")
	if prefix == "" {
		return fmt.Errorf("nothing to complete: pass what you typed so far")
	}
	if *path == "" {
		p, err := history.DefaultPath()
		if err != nil {
			return err
		}
		*path = p
	}
	entries, err := history.Load(*path)
	if err != nil {
		return err
	}
	here, err := runsHere()
	if err != nil {
		return err
	}
	for _, cmd := range history.Match(entries, prefix, *limit, time.Now(), here) {
		// One suggestion per line, so a multi-line command is shown on one.
		fmt.Println(strings.ReplaceAll(cmd, "\n", `\n`))
	}
	return nil
}
