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

func TestExportCSVAllContacts(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(212) 555-0100", Zip: "10001"},
		{Name: "Grace Hopper", Email: "grace@example.com", Phone: "6175550101", Zip: "02108"},
		{Name: "Alan Turing", Email: "alan@example.com", Phone: "not-a-phone", Zip: "00000"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ada Lovelace,ada@example.com,2125550100,10001,New York,NY\n" +
		"Grace Hopper,grace@example.com,6175550101,02108,Boston,MA\n" +
		"Alan Turing,alan@example.com,not-a-phone,00000,,\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV = %q, want %q", got, want)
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
