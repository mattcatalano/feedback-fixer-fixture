package exports

import (
	"bytes"
	"encoding/csv"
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

// TestExportCSVIncludesAllContacts reproduces the reported bug: an export of
// 214 contacts produced only 213 rows because the last contact was dropped.
func TestExportCSVIncludesAllContacts(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "2125550100", Zip: "10001"},
		{Name: "Bob Newest", Email: "bob@example.com", Phone: "2125550101", Zip: "10001"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(records), len(cs)+1; got != want {
		t.Fatalf("ExportCSV wrote %d rows (including header), want %d", got, want)
	}
	var names []string
	for _, r := range records[1:] {
		names = append(names, r[0])
	}
	if got := strings.Join(names, ", "); got != "Ada Lovelace, Bob Newest" {
		t.Errorf("exported names = %q, want all contacts including the last one", got)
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
