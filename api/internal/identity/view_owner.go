package identity

import "context"

// CustomerViewOwner returns only the account's existing public profile ID,
// never the internal primary key, phone, session ID or any credential.
func (s *Service) CustomerViewOwner(ctx context.Context, session Session) (string, error) {
	if session.Realm != "customer" || session.Principal <= 0 {
		return "", ErrSession
	}
	var id string
	err := s.db.QueryRow(ctx, "SELECT public_id FROM customers WHERE id=$1", session.Principal).Scan(&id)
	return id, err
}
