// Command hunch suggests the shell command you are about to type.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/efeDaniels/hunch/internal/history"
)

const usage = `hunch suggests the command you are about to type.

Usage:
  hunch suggest [-n N] [-history FILE] <what you typed so far>

Example:
  hunch suggest npm r
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "suggest":
		if err := suggest(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "hunch:", err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "hunch: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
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
	for _, cmd := range history.Match(entries, prefix, *limit, time.Now()) {
		// One suggestion per line, so a multi-line command is shown on one.
		fmt.Println(strings.ReplaceAll(cmd, "\n", `\n`))
	}
	return nil
}
