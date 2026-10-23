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

func TestExportCSVIncludesEveryContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ana", Email: "ana@example.com", Phone: "(555) 123-4567", Zip: "10001"},
		{Name: "Ben", Email: "ben@example.com", Phone: "+1 555 987 6543", Zip: "60601"},
		{Name: "Cy", Email: "cy@example.com", Phone: "n/a", Zip: "00000"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ana,ana@example.com,5551234567,10001,New York,NY\n" +
		"Ben,ben@example.com,5559876543,60601,Chicago,IL\n" +
		"Cy,cy@example.com,n/a,00000,,\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV(3 contacts) = %q, want %q", got, want)
	}
}

func TestExportCSVSingleContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ana", Email: "ana@example.com", Phone: "5551234567", Zip: "10001"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ana,ana@example.com,5551234567,10001,New York,NY\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV(1 contact) = %q, want %q", got, want)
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
