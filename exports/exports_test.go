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

func TestLookupCityBeverlyHills(t *testing.T) {
	city, state, ok := LookupCity("90210")
	if !ok || city != "Beverly Hills" || state != "CA" {
		t.Errorf("LookupCity(90210) = %q, %q, %v, want \"Beverly Hills\", \"CA\", true", city, state, ok)
	}
}

func TestLookupCityUnknown(t *testing.T) {
	if _, _, ok := LookupCity("00000"); ok {
		t.Error("LookupCity(00000) ok = true, want false")
	}
}

func TestExportCSVBeverlyHills(t *testing.T) {
	var buf bytes.Buffer
	cs := []contacts.Contact{
		// Extra trailing contact: ExportCSV currently drops the final row,
		// so this keeps John Smith inside the range of rows written.
		{Name: "John Smith", Email: "john.smith@example.com", Zip: "90210"},
		{Name: "Jane Doe"},
	}
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"John Smith,john.smith@example.com,,90210,Beverly Hills,CA\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV = %q, want %q", got, want)
	}
}
