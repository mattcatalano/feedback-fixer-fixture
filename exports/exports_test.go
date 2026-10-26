package exports

import (
	"bytes"
	"encoding/csv"
	"testing"

	"github.com/mattcatalano/feedback-fixer-fixture/contacts"
)

func TestExportCSVIncludesEveryContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Alice", Email: "alice@example.com", Phone: "6175550001", Zip: "02108"},
		{Name: "Bob", Email: "bob@example.com", Phone: "6175550002", Zip: "02108"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), len(cs)+1; got != want {
		t.Fatalf("ExportCSV wrote %d rows for %d contacts, want %d (header + every contact)", got, len(cs), want)
	}
	last := rows[len(rows)-1]
	if last[0] != "Bob" {
		t.Errorf("last data row name = %q, want %q (last contact must not be dropped)", last[0], "Bob")
	}
}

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
