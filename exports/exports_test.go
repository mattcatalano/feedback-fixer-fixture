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

func TestExportCSVWritesEveryContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "2125550100", Zip: "10001"},
		{Name: "Grace Hopper", Email: "grace@example.com", Phone: "3125550200", Zip: "10001"},
		// Newest contact added last; must not be dropped.
		{Name: "Katherine Johnson", Email: "katherine@example.com", Phone: "4155550300", Zip: "10001"},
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
		t.Fatalf("ExportCSV wrote %d rows, want %d (header + %d contacts)", got, want, len(cs))
	}
	for i, c := range cs {
		if got := records[i+1][0]; got != c.Name {
			t.Errorf("row %d name = %q, want %q", i+1, got, c.Name)
		}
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
