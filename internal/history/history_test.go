package history

import (
	"reflect"
	"strings"
	"testing"
)

func commands(es []Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Command)
	}
	return out
}

func TestParsePlain(t *testing.T) {
	es, err := Parse(strings.NewReader("npm run dev\n\ngit status\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"npm run dev", "git status"}
	if got := commands(es); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !es[0].When.IsZero() {
		t.Fatalf("plain entry should have no timestamp, got %v", es[0].When)
	}
}

func TestParseExtended(t *testing.T) {
	es, err := Parse(strings.NewReader(": 1700000000:0;npm run dev\n: 1700000100:12;echo a;b\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"npm run dev", "echo a;b"}
	if got := commands(es); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if es[0].When.Unix() != 1700000000 {
		t.Fatalf("timestamp = %d", es[0].When.Unix())
	}
}

func TestParseMultiline(t *testing.T) {
	es, err := Parse(strings.NewReader(": 1700000000:0;for f in *; do\\\necho $f\\\ndone\nls\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"for f in *; do\necho $f\ndone", "ls"}
	if got := commands(es); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestParseMetafied(t *testing.T) {
	// "é" is 0xC3 0xA9 in UTF-8; zsh writes 0xA9 as 0x83 0x89.
	es, err := Parse(strings.NewReader("echo caf\xc3\x83\x89\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := es[0].Command; got != "echo café" {
		t.Fatalf("got %q", got)
	}
}
