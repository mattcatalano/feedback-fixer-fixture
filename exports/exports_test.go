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

func TestLookupCityZipPlus4(t *testing.T) {
	for _, zip := range []string{"10001-1234", "100011234"} {
		city, state, ok := LookupCity(zip)
		if !ok || city != "New York" || state != "NY" {
			t.Errorf("LookupCity(%q) = %q, %q, %v; want New York, NY, true", zip, city, state, ok)
		}
	}
}

func TestExportCSVFillsCityStateForZipPlus4(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ann", Email: "ann@example.com", Phone: "555-111-2222", Zip: "10001-1234"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	row := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")[1]
	want := "Ann,ann@example.com,5551112222,10001-1234,New York,NY"
	if row != want {
		t.Errorf("ExportCSV row = %q, want %q", row, want)
	}
}

func TestExportCSVIncludesLastContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ann", Email: "ann@example.com", Phone: "555-111-2222", Zip: "10001"},
		{Name: "Bob", Email: "bob@example.com", Phone: "555-333-4444", Zip: "60601"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if got, want := len(lines), len(cs)+1; got != want {
		t.Fatalf("ExportCSV wrote %d lines, want %d (header + %d contacts):\n%s", got, want, len(cs), buf.String())
	}
	if !strings.Contains(buf.String(), "bob@example.com") {
		t.Errorf("ExportCSV output is missing the last contact:\n%s", buf.String())
	}
}
