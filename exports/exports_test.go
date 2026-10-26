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

func TestExportCSVEveryContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ann", Email: "ann@x.com", Phone: "(555) 010-2233", Zip: "10001"},
		{Name: "Bob", Email: "bob@x.com", Phone: "555.010.8899", Zip: "60601"},
		{Name: "Cam", Email: "cam@x.com", Phone: "5550104455", Zip: "02108"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ann,ann@x.com,5550102233,10001,New York,NY\n" +
		"Bob,bob@x.com,5550108899,60601,Chicago,IL\n" +
		"Cam,cam@x.com,5550104455,02108,Boston,MA\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV() = %q, want %q", got, want)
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
