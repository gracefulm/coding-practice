package step4

import "strings"

func numUniqueEmails(emails []string) int {
	seen := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		canonicalEmail, ok := canonicalizeEmail(email)
		if !ok {
			continue
		}
		seen[canonicalEmail] = struct{}{}
	}
	return len(seen)
}

func canonicalizeEmail(email string) (string, bool) {
	local, domain, found := strings.Cut(email, "@")
	if !found || strings.Contains(domain, "@") {
		return "", false
	}
	local, _, _ = strings.Cut(local, "+")
	local = strings.ReplaceAll(local, ".", "")
	return local + "@" + domain, true
}
