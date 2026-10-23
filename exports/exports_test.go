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

func TestExportCSVSingleContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(555) 123-4567", Zip: "10001"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ada Lovelace,ada@example.com,5551234567,10001,New York,NY\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV(single) = %q, want %q", got, want)
	}
}

func TestExportCSVIncludesLastContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "555-123-4567", Zip: "10001"},
		{Name: "Alan Turing", Email: "alan@example.com", Phone: "555-987-6543", Zip: "60601"},
		{Name: "Grace Hopper", Email: "grace@example.com", Phone: "not a phone", Zip: "00000"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ada Lovelace,ada@example.com,5551234567,10001,New York,NY\n" +
		"Alan Turing,alan@example.com,5559876543,60601,Chicago,IL\n" +
		"Grace Hopper,grace@example.com,not a phone,00000,,\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV(multi) = %q, want %q", got, want)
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
