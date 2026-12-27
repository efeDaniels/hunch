package history

import "strings"

// Match returns the distinct commands that start with prefix, most recently
// used first, at most limit of them (limit <= 0 means no limit). A command
// equal to the prefix is left out: there is nothing left to suggest.
func Match(entries []Entry, prefix string, limit int) []string {
	var out []string
	seen := make(map[string]bool)
	for i := len(entries) - 1; i >= 0; i-- {
		cmd := entries[i].Command
		if cmd == prefix || seen[cmd] || !strings.HasPrefix(cmd, prefix) {
			continue
		}
		seen[cmd] = true
		out = append(out, cmd)
		if limit > 0 && len(out) == limit {
			break
		}
	}
	return out
}
