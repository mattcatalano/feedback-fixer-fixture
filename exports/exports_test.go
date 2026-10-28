package exports

import (
	"bytes"
	"encoding/csv"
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
		{Name: "Alice", Email: "alice@example.com", Phone: "5551234567", Zip: "10001"},
		{Name: "Bob", Email: "bob@example.com", Phone: "5559876543", Zip: "60601"},
		{Name: "Carol", Email: "carol@example.com", Phone: "5555555555", Zip: "00000"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(&buf)
	header, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(header) == 0 {
		t.Fatal("ExportCSV wrote no header")
	}
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), len(cs); got != want {
		t.Fatalf("ExportCSV wrote %d data rows, want %d", got, want)
	}
	last := rows[len(rows)-1]
	if last[0] != cs[len(cs)-1].Name || last[1] != cs[len(cs)-1].Email {
		t.Errorf("last data row = %v, want name %q email %q", last, cs[len(cs)-1].Name, cs[len(cs)-1].Email)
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
