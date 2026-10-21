package admin

// Case access is granted by operational function or explicit responsibility.
// Creating a finance referral doesn't grant general access to finance cases.
func caseCategories(role string) []string {
	switch role {
	case "super_admin", "operations":
		return []string{"booking", "payment", "refund", "payout", "verification", "login", "safety", "technical", "marketing", "privacy", "other"}
	case "support":
		return []string{"booking", "login", "technical", "privacy", "other"}
	case "verification":
		return []string{"verification"}
	case "finance":
		return []string{"payment", "refund", "payout"}
	case "trust":
		return []string{"safety"}
	default:
		return []string{}
	}
}
func caseVisible(p Principal, category, creator string, owner *string) bool {
	if creator == p.ID || owner != nil && *owner == p.ID {
		return true
	}
	for _, c := range caseCategories(p.Role) {
		if c == category {
			return true
		}
	}
	return false
}
