// Package dirlog remembers which directory commands were run in, which the
// zsh history file does not say.
//
// The log has one line per run: the time, a hash of the command and the
// directory, separated by tabs. The hash is enough to recognise a command that
// is in the history file, and it keeps commands that zsh was told to leave out
// of its history from being written down here instead.
package dirlog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// maxSize is how large the log may get, in bytes, before its older half is
// dropped. It holds some 10,000 runs, and old ones hardly count anyway.
const maxSize = 1 << 20

// Runs holds when commands were run in one directory. A nil Runs is empty.
type Runs map[string][]time.Time

// Of returns when cmd was run.
func (r Runs) Of(cmd string) []time.Time { return r[key(cmd)] }

// key identifies a command in the log. The history file loses the space around
// a command, so that does not count.
func key(cmd string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(cmd)))
	return hex.EncodeToString(sum[:8])
}

// DefaultPath returns where the log is kept: hunch/dirs in $XDG_DATA_HOME if
// set, otherwise in ~/.local/share.
func DefaultPath() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return filepath.Join(d, "hunch", "dirs"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "hunch", "dirs"), nil
}

// Record adds a run of cmd in dir to the log at path, creating it if needed.
func Record(path, dir, cmd string, when time.Time) error {
	if strings.TrimSpace(cmd) == "" {
		return nil
	}
	dir = resolve(dir)
	if strings.Contains(dir, "\n") {
		return fmt.Errorf("cannot record a directory with a line break in its name: %q", dir)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	// One write per line, so shells that record at once do not mix lines.
	_, err = fmt.Fprintf(f, "%d\t%s\t%s\n", when.Unix(), key(cmd), dir)
	info, statErr := f.Stat()
	if err := errors.Join(err, statErr, f.Close()); err != nil {
		return err
	}
	if info.Size() > maxSize {
		return trim(path)
	}
	return nil
}

// trim drops the older half of the log. A run that another shell records at
// that very moment can be lost, which only makes one command count a bit less.
func trim(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	data = data[len(data)/2:]
	data = data[bytes.IndexByte(data, '\n')+1:]
	tmp, err := os.CreateTemp(filepath.Dir(path), "dirs-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Load reads from the log at path what was run in dir. It is not an error if
// there is no log yet, and lines it cannot read are skipped.
func Load(path, dir string) (Runs, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	dir = resolve(dir)
	runs := make(Runs)
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.SplitN(line, "\t", 3)
		if len(f) != 3 || f[2] != dir {
			continue
		}
		secs, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil {
			continue
		}
		runs[f[1]] = append(runs[f[1]], time.Unix(secs, 0))
	}
	return runs, nil
}

// resolve follows symbolic links, so that a directory is the same one however
// it was reached.
func resolve(dir string) string {
	if p, err := filepath.EvalSymlinks(dir); err == nil {
		return p
	}
	return dir
}
