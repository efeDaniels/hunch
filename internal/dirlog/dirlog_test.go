package dirlog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var when = time.Unix(1_800_000_000, 0)

func record(t *testing.T, path, dir, cmd string, when time.Time) {
	t.Helper()
	if err := Record(path, dir, cmd, when); err != nil {
		t.Fatal(err)
	}
}

func load(t *testing.T, path, dir string) Runs {
	t.Helper()
	runs, err := Load(path, dir)
	if err != nil {
		t.Fatal(err)
	}
	return runs
}

func TestRecordAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "dirs")
	a, b := t.TempDir(), t.TempDir()
	record(t, path, a, "npm run dev", when)
	record(t, path, a, "npm run dev", when.Add(time.Minute))
	record(t, path, b, "npm run dev", when)
	record(t, path, a, "for f in *; do\necho $f\ndone", when)
	record(t, path, a, " \n", when)

	runs := load(t, path, a)
	if got := runs.Of("npm run dev"); len(got) != 2 || !got[0].Equal(when) || !got[1].Equal(when.Add(time.Minute)) {
		t.Fatalf("npm run dev: got %v", got)
	}
	if got := runs.Of("for f in *; do\necho $f\ndone"); len(got) != 1 {
		t.Fatalf("multi-line command: got %v", got)
	}
	if got := runs.Of("npm run build"); got != nil {
		t.Fatalf("never run: got %v", got)
	}
	if len(runs) != 2 {
		t.Fatalf("got %d commands, want 2: %v", len(runs), runs)
	}
}

func TestSpaceAroundCommandDoesNotCount(t *testing.T) {
	path, dir := filepath.Join(t.TempDir(), "dirs"), t.TempDir()
	record(t, path, dir, "  make test \n", when)
	if got := load(t, path, dir).Of("make test"); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestLogIsPrivate(t *testing.T) {
	path, dir := filepath.Join(t.TempDir(), "dirs"), t.TempDir()
	record(t, path, dir, "export TOKEN=hunter2", when)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "TOKEN") || strings.Contains(string(data), "hunter2") {
		t.Fatalf("the log holds the command: %q", data)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("log is %o, want 600", perm)
	}
}

func TestLoadThroughSymlink(t *testing.T) {
	path, dir := filepath.Join(t.TempDir(), "dirs"), t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skip(err)
	}
	record(t, path, link, "make", when)
	if got := load(t, path, dir).Of("make"); len(got) != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestLoadMissingAndDamaged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(t.TempDir(), "dirs")
	if got := load(t, path, dir).Of("make"); got != nil {
		t.Fatalf("no log: got %v", got)
	}
	if err := os.WriteFile(path, []byte("junk\n\nx\ty\t"+dir+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	record(t, path, dir, "make", when)
	if runs := load(t, path, dir); len(runs) != 1 || len(runs.Of("make")) != 1 {
		t.Fatalf("damaged log: got %v", runs)
	}
}

func TestLogIsTrimmed(t *testing.T) {
	path, dir := filepath.Join(t.TempDir(), "dirs"), t.TempDir()
	record(t, path, dir, "oldest", when)
	line, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	filler := strings.Repeat("1\t0000000000000000\t/elsewhere\n", maxSize/30+1)
	if err := os.WriteFile(path, append(line, filler...), 0o600); err != nil {
		t.Fatal(err)
	}
	record(t, path, dir, "newest", when)

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() > maxSize/2+100 || info.Mode().Perm() != 0o600 {
		t.Fatalf("after trimming: %d bytes, mode %o", info.Size(), info.Mode().Perm())
	}
	runs := load(t, path, dir)
	if runs.Of("oldest") != nil || len(runs.Of("newest")) != 1 {
		t.Fatalf("want only the newest run, got %v", runs)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*")); len(left) != 1 {
		t.Fatalf("temporary file left behind: %v", left)
	}
}
