// Package subscription contains the relaunch commercial rules without database,
// HTTP, gateway, wallet, campaign-send, or clock side effects.
package subscription

import (
	"encoding/json"
	"errors"
	"math"
	"strconv"
)

var ErrAmount = errors.New("subscription.invalid_amount")

// Rial is an exact, nonnegative integer amount. Its JSON representation is always
// a decimal string, including zero; JSON numbers are deliberately rejected.
type Rial int64

func ParseRial(s string) (Rial, error) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, ErrAmount
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, ErrAmount
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, ErrAmount
	}
	return Rial(n), nil
}

// FromToman converts a whole-Toman amount without floating point or overflow.
func FromToman(toman int64) (Rial, error) {
	if toman < 0 || toman > math.MaxInt64/10 {
		return 0, ErrAmount
	}
	return Rial(toman * 10), nil
}

// Toman rejects fractional Toman instead of silently rounding them.
func (r Rial) Toman() (int64, error) {
	if r < 0 || r%10 != 0 {
		return 0, ErrAmount
	}
	return int64(r) / 10, nil
}

func (r Rial) String() string { return strconv.FormatInt(int64(r), 10) }

func (r Rial) MarshalJSON() ([]byte, error) {
	if r < 0 {
		return nil, ErrAmount
	}
	return json.Marshal(r.String())
}

func (r *Rial) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return ErrAmount
	}
	n, err := ParseRial(s)
	if err != nil {
		return err
	}
	*r = n
	return nil
}
