package publicsite

// Registry rules are shared with host-scoped discovery queries, so legacy
// non-DNS or reserved names remain canonical on the platform path.
func UsernamePattern() string { return label.String() }
func ReservedUsernames() []string {
	names := make([]string, 0, len(reserved))
	for name := range reserved {
		names = append(names, name)
	}
	return names
}
