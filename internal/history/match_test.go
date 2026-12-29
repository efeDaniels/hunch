package history

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

var now = time.Unix(1_800_000_000, 0)

// ran returns n runs of cmd, all of them the given number of days before now.
func ran(cmd string, n int, days float64) []Entry {
	when := now.Add(-time.Duration(days * 24 * float64(time.Hour)))
	var es []Entry
	for range n {
		es = append(es, Entry{Command: cmd, When: when})
	}
	return es
}

// untimed returns n runs of cmd without timestamps.
func untimed(cmd string, n int) []Entry {
	var es []Entry
	for range n {
		es = append(es, Entry{Command: cmd})
	}
	return es
}

func join(parts ...[]Entry) []Entry {
	var es []Entry
	for _, p := range parts {
		es = append(es, p...)
	}
	return es
}

func TestMatch(t *testing.T) {
	es := []Entry{
		{Command: "npm run start"},
		{Command: "npm run dev"},
		{Command: "git status"},
		{Command: "npm r"},
		{Command: "npm run dev"},
		{Command: "npm run build"},
	}
	got := Match(es, "npm r", 0, now)
	want := []string{"npm run dev", "npm run build", "npm run start"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := Match(es, "npm r", 2, now); !reflect.DeepEqual(got, want[:2]) {
		t.Fatalf("limit 2: got %q, want %q", got, want[:2])
	}
	if got := Match(es, "cargo", 0, now); got != nil {
		t.Fatalf("expected no matches, got %q", got)
	}
}

func TestMatchRanking(t *testing.T) {
	tests := []struct {
		name    string
		entries []Entry
		want    []string
	}{
		{
			"often beats a single recent run",
			join(ran("go test", 5, 2), ran("go vet", 1, 0)),
			[]string{"go test", "go vet"},
		},
		{
			"an old favourite makes way",
			join(ran("go test", 10, 40), ran("go vet", 1, 0)),
			[]string{"go vet", "go test"},
		},
		{
			"run equally often, most recent first",
			join(ran("go vet", 3, 1), ran("go test", 3, 4), ran("go build", 3, 0)),
			[]string{"go build", "go vet", "go test"},
		},
		{
			"same time, last in the file first",
			join(ran("go vet", 1, 1), ran("go test", 1, 1)),
			[]string{"go test", "go vet"},
		},
		{
			"too old to score, last in the file first",
			join(ran("go vet", 1, 50_000), ran("go test", 1, 50_000)),
			[]string{"go test", "go vet"},
		},
		{
			"a future timestamp counts as one run now",
			join(ran("go vet", 1, -10_000), ran("go test", 2, 0)),
			[]string{"go test", "go vet"},
		},
		{
			"no timestamps: often beats a single recent run",
			join(untimed("go test", 5), untimed("ls", 200), untimed("go vet", 1)),
			[]string{"go test", "go vet"},
		},
		{
			"no timestamps: an old favourite makes way",
			join(untimed("go test", 10), untimed("ls", 4000), untimed("go vet", 1)),
			[]string{"go vet", "go test"},
		},
		{
			"plain entries from before timestamps were on are older than those after",
			join(untimed("go test", 5), ran("go vet", 1, 30), ran("go build", 1, 0)),
			[]string{"go build", "go test", "go vet"},
		},
		{
			"plain entries from after timestamps were off are recent",
			join(ran("go test", 5, 40), untimed("go vet", 1)),
			[]string{"go vet", "go test"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Match(tt.entries, "go ", 0, now); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// The limit has to apply after ranking, not to the most recent matches.
func TestMatchLimitKeepsBest(t *testing.T) {
	es := join(ran("go test", 5, 2), ran("go vet", 1, 0), ran("go build", 1, 0))
	if got := Match(es, "go ", 1, now); !reflect.DeepEqual(got, []string{"go test"}) {
		t.Fatalf("got %q", got)
	}
}

func BenchmarkMatch(b *testing.B) {
	es, err := Parse(strings.NewReader(strings.Repeat("npm run dev\ngit status\nnpm run build\n", 33_000)))
	if err != nil {
		b.Fatal(err)
	}
	for range b.N {
		Match(es, "npm r", 10, now)
	}
}
