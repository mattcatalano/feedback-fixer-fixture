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
		{Name: "Ana", Email: "ana@example.com", Phone: "(555) 123-4567", Zip: "10001"},
		{Name: "Ben", Email: "ben@example.com", Phone: "555-987-6543", Zip: "60601"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), 1+len(cs); got != want {
		t.Fatalf("ExportCSV wrote %d rows, want %d (header + %d contacts): %q", got, want, len(cs), rows)
	}
	if got, want := rows[2], []string{"Ben", "ben@example.com", "5559876543", "60601", "Chicago", "IL"}; !equalRows(got, want) {
		t.Errorf("last contact row = %q, want %q", got, want)
	}
}

func equalRows(a, b []string) bool {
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
