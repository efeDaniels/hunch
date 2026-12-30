package history

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/efeDaniels/hunch/internal/dirlog"
)

const (
	// halfLife is how long it takes for a run to count half as much. At a
	// week, a command run daily stays above one typed once a moment ago, and
	// one that was run a lot last month but not since makes way for it.
	halfLife = 7 * 24 * time.Hour

	// untimedStep is how far apart two commands are taken to be when the
	// history file has no timestamps, which is about 100 commands a day.
	untimedStep = 24 * time.Hour / 100

	// hereWeight is how many times over a run in the current directory
	// counts. It lets the few times you ran something in this project win
	// from what you run all day in another, without hiding the latter.
	hereWeight = 10
)

// Match returns the distinct commands that start with prefix, best guess
// first, at most limit of them (limit <= 0 means no limit). A command equal
// to the prefix is left out: there is nothing left to suggest.
//
// Every run of a command adds to its score, and a run counts half as much for
// each halfLife that has passed between it and now. Commands with the same
// score are ordered by which was used last.
//
// here says what was run in the current directory, and those runs count
// hereWeight times. It may be nil if that is not known.
func Match(entries []Entry, prefix string, limit int, now time.Time, here dirlog.Runs) []string {
	var out []string
	scores := make(map[string]float64)
	age := 0.0 // of the entry at i, in half-lives
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e.When.IsZero() {
			// No timestamp, so go by its place in the file: a little older
			// than the entry after it.
			age += float64(untimedStep) / float64(halfLife)
		} else {
			age = halfLives(now, e.When)
		}
		if e.Command == prefix || !strings.HasPrefix(e.Command, prefix) {
			continue
		}
		if _, seen := scores[e.Command]; !seen {
			out = append(out, e.Command)
		}
		scores[e.Command] += math.Exp2(-age)
	}
	for _, cmd := range out {
		for _, when := range here.Of(cmd) {
			// The history has this run too, and it was counted once above.
			scores[cmd] += (hereWeight - 1) * math.Exp2(-halfLives(now, when))
		}
	}
	// out is in last-used order here, and a stable sort keeps that for ties.
	slices.SortStableFunc(out, func(a, b string) int {
		return cmp.Compare(scores[b], scores[a])
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// halfLives returns how many half-lives lie between when and now. A time in the
// future (a clock that was wrong) counts as now.
func halfLives(now, when time.Time) float64 {
	return max(0, float64(now.Sub(when))/float64(halfLife))
}
