package contacts

import (
	"errors"
	"strings"
)

// ErrInvalidPhone is returned for input that is not a US phone number.
var ErrInvalidPhone = errors.New("contacts: invalid phone number")

// NormalizePhone reduces a US phone number in any common format to its ten
// digits, e.g. "(555) 123-4567" and "+1 555 123 4567" both become
// "5551234567".
func NormalizePhone(raw string) (string, error) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	switch {
	case len(d) == 10:
		return d, nil
	case len(d) == 11 && d[0] == '1':
		return d[1:11], nil
	default:
		return "", ErrInvalidPhone
	}
}
