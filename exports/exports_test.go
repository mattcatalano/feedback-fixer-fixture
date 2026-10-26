package exports

import (
	"bytes"
	"testing"
)

func TestExportCSVHeaderOnlyForNoContacts(t *testing.T) {
	var buf bytes.Buffer
	if err := ExportCSV(&buf, nil); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "name,email,phone,zip,city,state\n"; got != want {
		t.Errorf("ExportCSV(nil) = %q, want %q", got, want)
	}
}

func TestLookupCityFiveDigit(t *testing.T) {
	city, state, ok := LookupCity("10001")
	if !ok || city != "New York" || state != "NY" {
		t.Errorf("LookupCity(10001) = %q, %q, %v", city, state, ok)
	}
}

func TestLookupCityUnknown(t *testing.T) {
	if _, _, ok := LookupCity("00000"); ok {
		t.Error("LookupCity(00000) ok = true, want false")
	}
}

func TestLookupCityReportedZips(t *testing.T) {
	cases := []struct {
		zip, city, state string
	}{
		{"02108", "Boston", "MA"},
		{"60601", "Chicago", "IL"},
		{"94110", "San Francisco", "CA"},
	}
	for _, c := range cases {
		city, state, ok := LookupCity(c.zip)
		if !ok {
			t.Errorf("LookupCity(%q) ok = false, want %s, %s", c.zip, c.city, c.state)
			continue
		}
		if city != c.city || state != c.state {
			t.Errorf("LookupCity(%q) = %q, %q, want %q, %q", c.zip, city, state, c.city, c.state)
		}
	}
}
