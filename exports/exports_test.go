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

func TestExportCSVDoesNotDropLastRow(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ana", Email: "ana@x.com", Phone: "(555) 123-4567", Zip: "02108"},
		{Name: "Ben", Email: "ben@x.com", Phone: "555-987-6543", Zip: "10001"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ana,ana@x.com,5551234567,02108,Boston,MA\n" +
		"Ben,ben@x.com,5559876543,10001,New York,NY\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV = %q, want %q", got, want)
	}
}

func TestExportCSVSingleContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ana", Email: "ana@x.com", Phone: "(555) 123-4567", Zip: "02108"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ana,ana@x.com,5551234567,02108,Boston,MA\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV = %q, want %q", got, want)
	}
}
