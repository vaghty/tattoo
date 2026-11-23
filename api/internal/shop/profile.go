package shop

import "strings"

// ValidateProfileField uses the same text and publication constraints as a
// workspace save, without running scheduling or publication transitions.
func ValidateProfileField(field, value string, published bool) error {
	max, ok := map[string]int{"name": 100, "address": 300, "neighborhood": 100, "bio": 240}[field]
	if !ok || !validText(value, max, false) {
		return ErrInvalid
	}
	if published && field != "bio" && strings.TrimSpace(value) == "" {
		return ErrIncomplete
	}
	return nil
}
