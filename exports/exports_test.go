package exports

import (
	"bytes"
	"strings"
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

// TestExportCSVIncludesEveryContact reproduces the reported bug: the last
// contact in the slice was missing from the downloaded CSV.
func TestExportCSVIncludesEveryContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Alice Smith", Email: "alice@example.com", Phone: "555-111-2222", Zip: "02108"},
		{Name: "Bob Jones", Email: "bob@example.com", Phone: "555-333-4444", Zip: "60601"},
		{Name: "Carol White", Email: "carol@example.com", Phone: "(555) 555-6666", Zip: "10001"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if got, want := len(lines), len(cs)+1; got != want {
		t.Fatalf("ExportCSV wrote %d lines, want header + %d rows; output:\n%s", got, len(cs), buf.String())
	}
	wantLast := "Carol White,carol@example.com,5555556666,10001,New York,NY"
	if got := lines[len(lines)-1]; got != wantLast {
		t.Errorf("last row = %q, want %q", got, wantLast)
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
