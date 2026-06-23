package middleware

import "strings"

func SanitizeString(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, s)
	return s
}

func SanitizeCustomerName(name string) string {
	name = SanitizeString(name)
	if len(name) > 100 {
		name = name[:100]
	}
	return name
}
