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

func TestExportCSVSingleContact(t *testing.T) {
	var buf bytes.Buffer
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(555) 123-4567", Zip: "10001"},
	}
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ada Lovelace,ada@example.com,5551234567,10001,New York,NY\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV = %q, want %q", got, want)
	}
}

func TestExportCSVIncludesLastContact(t *testing.T) {
	var buf bytes.Buffer
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(555) 123-4567", Zip: "10001"},
		{Name: "Grace Hopper", Email: "grace@example.com", Phone: "+1 555 987 6543", Zip: "60601"},
		{Name: "Alan Turing", Email: "alan@example.com", Phone: "not-a-phone", Zip: "00000"},
	}
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(buf.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), len(cs)+1; got != want {
		t.Fatalf("ExportCSV wrote %d rows, want %d (header + %d contacts)", got, want, len(cs))
	}
	wantLast := []string{"Alan Turing", "alan@example.com", "not-a-phone", "00000", "", ""}
	last := rows[len(rows)-1]
	if strings.Join(last, ",") != strings.Join(wantLast, ",") {
		t.Errorf("last row = %v, want %v", last, wantLast)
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
