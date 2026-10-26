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

func TestExportCSVWritesEveryContactRow(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ana Ruiz", Email: "ana@example.com", Phone: "(555) 123-4567", Zip: "10001"},
		{Name: "Ben Cole", Email: "ben@example.com", Phone: "555-987-6543", Zip: "33101"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	// Header plus one row per contact, including the last one.
	if got, want := len(rows), 1+len(cs); got != want {
		t.Fatalf("ExportCSV wrote %d rows, want %d: %q", got, want, rows)
	}
	if got, want := rows[1], []string{"Ana Ruiz", "ana@example.com", "5551234567", "10001", "New York", "NY"}; !slicesEqual(got, want) {
		t.Errorf("row 1 = %q, want %q", got, want)
	}
	if got, want := rows[2], []string{"Ben Cole", "ben@example.com", "5559876543", "33101", "Miami", "FL"}; !slicesEqual(got, want) {
		t.Errorf("row 2 = %q, want %q", got, want)
	}
}

func TestExportCSVSingleContactWritesRow(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ana Ruiz", Email: "ana@example.com", Phone: "(555) 123-4567", Zip: "10001"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), 2; got != want {
		t.Fatalf("ExportCSV wrote %d rows, want %d: %q", got, want, rows)
	}
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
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
