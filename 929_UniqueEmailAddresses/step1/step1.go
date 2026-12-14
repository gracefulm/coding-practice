package step1

import (
	"fmt"
	"strings"
)

func numUniqueEmails(emails []string) int {
	var numUnique int
	seen := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		normalizedEmail, ok := normalizeEmail(email)
		if !ok {
			continue
		}
		if _, ok := seen[normalizedEmail]; !ok {
			numUnique++
			seen[normalizedEmail] = struct{}{}
		}
	}
	return numUnique
}

func normalizeEmail(email string) (string, bool) {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return "", false
	}
	normalizedLocal := []rune{}
	for _, r := range parts[0] {
		switch {
		case string(r) == "+":
			return fmt.Sprintf("%s@%s", string(normalizedLocal), parts[1]), true
		case string(r) == ".":
			continue
		default:
			normalizedLocal = append(normalizedLocal, r)
		}
	}
	return fmt.Sprintf("%s@%s", string(normalizedLocal), parts[1]), true
}
