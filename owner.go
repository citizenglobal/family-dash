package dashboard

import "strings"

// Initials maps each owner to the short label drawn in front of their
// entries: the owner's first letter, uppercased ("Eli" -> "E"). Owners that
// share a first letter get as many letters as it takes to tell them apart,
// first one uppercased ("Amadeus" -> "Am", "Aron" -> "Ar"). Empty owners
// are left out.
func Initials(owners []string) map[string]string {
	result := make(map[string]string, len(owners))
	for _, owner := range owners {
		if owner == "" {
			continue
		}
		runes := []rune(owner)
		n := 1
		for ; n < len(runes); n++ {
			if !sharesPrefix(owner, runes[:n], owners) {
				break
			}
		}
		result[owner] = strings.ToUpper(string(runes[:1])) + string(runes[1:n])
	}
	return result
}

// sharesPrefix reports whether any owner other than self starts with
// prefix, ignoring case.
func sharesPrefix(self string, prefix []rune, owners []string) bool {
	p := strings.ToLower(string(prefix))
	for _, other := range owners {
		if other == self {
			continue
		}
		if strings.HasPrefix(strings.ToLower(other), p) {
			return true
		}
	}
	return false
}
