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

// TestExportCSVWritesEveryContact covers the reported feedback: exporting the
// three contacts below must produce three data rows, but the last one was
// missing from the CSV.
func TestExportCSVWritesEveryContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Bob", Email: "bob@gmail.com", Phone: "212-555-0163", Zip: "10001"},
		{Name: "Sarah", Email: "sarah@gmail.com", Phone: "(312) 555-0148", Zip: "60601"},
		{Name: "Mike", Email: "mike@gmail.com", Phone: "305.555.0111", Zip: "33101"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Bob,bob@gmail.com,2125550163,10001,New York,NY\n" +
		"Sarah,sarah@gmail.com,3125550148,60601,Chicago,IL\n" +
		"Mike,mike@gmail.com,3055550111,33101,Miami,FL\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV output = %q, want %q", got, want)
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
