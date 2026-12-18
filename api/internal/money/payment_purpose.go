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

// RestrictToSubscriptions is a one-way startup decision, before sharing Store
// with any handler or worker. Historical purposes remain readable.
func (s *Store) RestrictToSubscriptions() {
	s.subscriptionOnly = true
	s.RefundsEnabled = false
	s.PayoutsEnabled = false
	s.KYCEnabled = false
	s.SMSEnabled = false
}
func (s *Store) SubscriptionOnly() bool { return s.subscriptionOnly }
