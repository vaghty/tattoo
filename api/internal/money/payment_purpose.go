package money

// supportedPaymentPurpose lists the purposes this worker can fully account for.
// Add a purpose only together with its capture and recovery dispatch. In
// particular subscription income must never fall through to wallet allocation.
func supportedPaymentPurpose(purpose string) bool {
	switch purpose {
	case "topup", "booking", "settlement", "sms", "subscription":
		return true
	default:
		return false
	}
}
