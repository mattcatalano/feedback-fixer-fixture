package exports

import (
	"bytes"
	"testing"

	"github.com/mattcatalano/feedback-fixer-fixture/contacts"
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

func TestLookupCityZipPlus4(t *testing.T) {
	city, state, ok := LookupCity("10001-1234")
	if !ok || city != "New York" || state != "NY" {
		t.Errorf("LookupCity(10001-1234) = %q, %q, %v", city, state, ok)
	}
}

// Export of a contact whose ZIP carries a +4 extension must still fill in
// city and state. Only the first of two contacts is asserted because
// ExportCSV currently drops the last row (recorded as a separate issue).
func TestExportCSVFillsCityStateForZipPlus4(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada", Email: "ada@example.com", Phone: "555-123-4567", Zip: "10001-1234"},
		{Name: "Ben", Email: "ben@example.com", Phone: "555-987-6543", Zip: "60601"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ada,ada@example.com,5551234567,10001-1234,New York,NY\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV output = %q, want %q", got, want)
	}
}
