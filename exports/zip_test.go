package exports

import "testing"

// Contacts often carry ZIP+4 codes (e.g. "02108-1234"). LookupCity must
// resolve them via their five-digit base instead of reporting them unknown,
// otherwise the CSV export leaves city and state empty.
func TestLookupCityZipPlus4(t *testing.T) {
	city, state, ok := LookupCity("02108-1234")
	if !ok || city != "Boston" || state != "MA" {
		t.Errorf("LookupCity(02108-1234) = %q, %q, %v; want %q, %q, true", city, state, ok, "Boston", "MA")
	}
}

func TestLookupCityZipPlus4NoDash(t *testing.T) {
	city, state, ok := LookupCity("100011234")
	if !ok || city != "New York" || state != "NY" {
		t.Errorf("LookupCity(100011234) = %q, %q, %v; want %q, %q, true", city, state, ok, "New York", "NY")
	}
}

func TestLookupCityZipPlus4UnknownBase(t *testing.T) {
	if _, _, ok := LookupCity("00000-1234"); ok {
		t.Error("LookupCity(00000-1234) ok = true, want false")
	}
}

func TestLookupCityGarbageStillUnknown(t *testing.T) {
	for _, zip := range []string{"", "1234", "123456", "12345678", "abcde-fghi"} {
		if _, _, ok := LookupCity(zip); ok {
			t.Errorf("LookupCity(%q) ok = true, want false", zip)
		}
	}
}
