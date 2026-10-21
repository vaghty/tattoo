package money

import "errors"

var ErrIdentityMismatch = errors.New("money.identity_mismatch")

// Never expose vendor messages, request bodies or credentials in errors/logs.
type GatewayError struct {
	Status int
	Code   string
	Cause  error
}

func (e *GatewayError) Error() string { return "money.gateway_error" }
func (e *GatewayError) Unwrap() error { return e.Cause }
