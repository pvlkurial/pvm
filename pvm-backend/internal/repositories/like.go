package repositories

import "strings"

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// EscapeLike makes user input match literally inside a LIKE/ILIKE pattern, so
// a search for "50%" or "a_b" does not act as a wildcard.
func EscapeLike(s string) string {
	return likeEscaper.Replace(s)
}
