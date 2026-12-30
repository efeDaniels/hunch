// Package history reads zsh history files.
package history

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Entry is one command from the history file.
type Entry struct {
	Command string
	// When is the zero time if the file has no timestamps
	// (zsh keeps them only with EXTENDED_HISTORY: SHARE_HISTORY writes them
	// too, but they are gone when the shell exits and saves the file again).
	When time.Time
}

// DefaultPath returns the history file zsh would use: $HISTFILE if set,
// otherwise ~/.zsh_history.
func DefaultPath() (string, error) {
	if p := os.Getenv("HISTFILE"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".zsh_history"), nil
}

// Load reads the history file at path, oldest entry first.
func Load(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

// Parse reads zsh history from r, oldest entry first. It understands both
// the plain format (one command per line) and the extended format
// (": <start>:<elapsed>;<command>"), and joins multi-line commands, which
// zsh stores with a backslash at the end of each continued line.
func Parse(r io.Reader) ([]Entry, error) {
	var entries []Entry
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)

	var pending []string
	flush := func() {
		if len(pending) == 0 {
			return
		}
		raw := strings.Join(pending, "\n")
		pending = pending[:0]
		cmd, when := splitExtended(raw)
		cmd = strings.TrimSpace(cmd)
		if cmd != "" {
			entries = append(entries, Entry{Command: cmd, When: when})
		}
	}

	for sc.Scan() {
		line := string(unmetafy(sc.Bytes()))
		if strings.HasSuffix(line, `\`) {
			pending = append(pending, strings.TrimSuffix(line, `\`))
			continue
		}
		pending = append(pending, line)
		flush()
	}
	flush()
	return entries, sc.Err()
}

// splitExtended strips the ": <start>:<elapsed>;" prefix if there is one.
func splitExtended(raw string) (string, time.Time) {
	if !strings.HasPrefix(raw, ": ") {
		return raw, time.Time{}
	}
	semi := strings.IndexByte(raw, ';')
	if semi < 0 {
		return raw, time.Time{}
	}
	start, _, ok := strings.Cut(raw[2:semi], ":")
	if !ok {
		return raw, time.Time{}
	}
	secs, err := strconv.ParseInt(strings.TrimSpace(start), 10, 64)
	if err != nil {
		return raw, time.Time{}
	}
	return raw[semi+1:], time.Unix(secs, 0)
}

// unmetafy undoes zsh's "metafied" encoding, in which some bytes (mostly
// those of non-ASCII characters) are written as 0x83 followed by the byte
// XOR 0x20.
func unmetafy(b []byte) []byte {
	const meta = 0x83
	if bytes.IndexByte(b, meta) < 0 {
		return b
	}
	out := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == meta && i+1 < len(b) {
			i++
			out = append(out, b[i]^0x20)
			continue
		}
		out = append(out, b[i])
	}
	return out
}
