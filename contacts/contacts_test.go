package contacts

import (
	"errors"
	"testing"
)

func TestNormalizePhoneTenDigitFormats(t *testing.T) {
	for _, raw := range []string{"(555) 123-4567", "555.123.4567", "555-123-4567", "5551234567"} {
		got, err := NormalizePhone(raw)
		if err != nil {
			t.Fatalf("NormalizePhone(%q): %v", raw, err)
		}
		if got != "5551234567" {
			t.Errorf("NormalizePhone(%q) = %q, want 5551234567", raw, got)
		}
	}
}

// Regression test: the leading-1 (country code) path used to return d[1:10],
// silently dropping the last digit.
func TestNormalizePhoneCountryCode(t *testing.T) {
	for _, raw := range []string{"+1 555 123 4567", "1-555-123-4567", "15551234567"} {
		got, err := NormalizePhone(raw)
		if err != nil {
			t.Fatalf("NormalizePhone(%q): %v", raw, err)
		}
		if got != "5551234567" {
			t.Errorf("NormalizePhone(%q) = %q, want 5551234567", raw, got)
		}
	}
}

func TestNormalizePhoneRejectsGarbage(t *testing.T) {
	for _, raw := range []string{"", "12345", "call me", "2 555 123 4567"} {
		if _, err := NormalizePhone(raw); !errors.Is(err, ErrInvalidPhone) {
			t.Errorf("NormalizePhone(%q) err = %v, want ErrInvalidPhone", raw, err)
		}
	}
}

func TestFilterByTag(t *testing.T) {
	cs := []Contact{
		{Name: "Ana", Tags: []string{"Buyer"}},
		{Name: "Ben", Tags: []string{"seller"}},
		{Name: "Cy", Tags: []string{" buyer ", "vip"}},
	}
	got := FilterByTag(cs, "buyer")
	if len(got) != 2 || got[0].Name != "Ana" || got[1].Name != "Cy" {
		t.Fatalf("FilterByTag = %+v", got)
	}
}
