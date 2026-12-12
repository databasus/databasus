package restore

import "regexp"

var rowSecurityEntry = regexp.MustCompile(`(?m)^\d+; \d+ \d+ (?:POLICY|ROW SECURITY) [^\n]*\n?`)

func excludeRowSecurity(listing string) (string, bool) {
	if !rowSecurityEntry.MatchString(listing) {
		return listing, false
	}
	return rowSecurityEntry.ReplaceAllString(listing, ""), true
}
