package exports

import (
	"bytes"
	"encoding/csv"
	"slices"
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
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(555) 123-4567", Zip: "10001"},
	}

	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}

	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(records), 2; got != want {
		t.Fatalf("ExportCSV wrote %d records, want %d (header + 1 data row): %q", got, want, records)
	}
	if want := []string{"name", "email", "phone", "zip", "city", "state"}; !slices.Equal(records[0], want) {
		t.Errorf("header = %q, want %q", records[0], want)
	}
	want := []string{"Ada Lovelace", "ada@example.com", "5551234567", "10001", "New York", "NY"}
	if !slices.Equal(records[1], want) {
		t.Errorf("data row = %q, want %q", records[1], want)
	}
}

func TestExportCSVMultipleContacts(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(555) 123-4567", Zip: "10001"},
		{Name: "Grace Hopper", Email: "grace@example.com", Phone: "555.987.6543", Zip: "02108"},
		{Name: "Alan Turing", Email: "alan@example.com", Phone: "555-555-0100", Zip: "33101"},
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
		t.Fatalf("ExportCSV wrote %d records, want %d (header + %d data rows): %q", got, want, len(cs), records)
	}
	if want := []string{"name", "email", "phone", "zip", "city", "state"}; !slices.Equal(records[0], want) {
		t.Errorf("header = %q, want %q", records[0], want)
	}

	wantRows := [][]string{
		{"Ada Lovelace", "ada@example.com", "5551234567", "10001", "New York", "NY"},
		{"Grace Hopper", "grace@example.com", "5559876543", "02108", "Boston", "MA"},
		{"Alan Turing", "alan@example.com", "5555550100", "33101", "Miami", "FL"},
	}
	for i, want := range wantRows {
		if got := records[i+1]; !slices.Equal(got, want) {
			t.Errorf("data row %d = %q, want %q", i, got, want)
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
