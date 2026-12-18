package hug

import (
	"strings"
	"unicode/utf8"
)

// PostgreSQL treats _, % and the escape character specially in ILIKE.
var escapeSearch = strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_")

// Try the same physical keys on a Russian or English keyboard. Avoid adding
// alternate matches for short, mixed-script or purely numeric queries.
func switchSearchLayout(term string) string {
	if utf8.RuneCountInString(term) < 3 {
		return ""
	}
	const en = "`qwertyuiop[]asdfghjkl;'zxcvbnm,."
	const ru = "ёйцукенгшщзхъфывапролджэячсмитьбю"
	hasLatin := strings.ContainsAny(term, "abcdefghijklmnopqrstuvwxyz")
	hasCyrillic := strings.ContainsAny(term, ru)
	if hasLatin == hasCyrillic {
		return ""
	}
	from, to := []rune(en), []rune(ru)
	if hasCyrillic {
		from, to = to, from
	}
	return strings.Map(func(r rune) rune {
		for i, key := range from {
			if r == key {
				return to[i]
			}
		}
		return r
	}, term)
}
