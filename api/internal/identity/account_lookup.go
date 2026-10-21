package identity

// AccountPhoneKey normalizes a verified-account lookup using the existing
// namespace. It grants no authority and never links customer/provider realms.
func (s *Service) AccountPhoneKey(raw string) ([]byte, error) {
	phone, err := Phone(raw)
	if err != nil {
		return nil, err
	}
	return s.keyed("phone", phone), nil
}
