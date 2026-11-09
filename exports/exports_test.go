package exports

import (
	"bytes"
	"encoding/csv"
	"fmt"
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
	c := contacts.Contact{
		Name:  "Ada Lovelace",
		Email: "ada@example.com",
		Phone: "5551234567",
		Zip:   "10001",
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, []contacts.Contact{c}); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), 2; got != want {
		t.Fatalf("ExportCSV(1 contact) produced %d rows, want %d (header + 1 data row)", got, want)
	}
	if got, want := rows[1][0], c.Name; got != want {
		t.Errorf("data row name = %q, want %q", got, want)
	}
	if got, want := rows[1][1], c.Email; got != want {
		t.Errorf("data row email = %q, want %q", got, want)
	}
}

func TestExportCSVWritesAllContacts(t *testing.T) {
	const n = 214
	cs := make([]contacts.Contact, n)
	for i := range cs {
		cs[i] = contacts.Contact{
			Name:  fmt.Sprintf("Contact %03d", i),
			Email: fmt.Sprintf("contact%03d@example.com", i),
			Phone: "5551234567",
			Zip:   "10001",
		}
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), n+1; got != want {
		t.Fatalf("ExportCSV(%d contacts) produced %d rows, want %d (header + %d data rows)", n, got, want, n)
	}
	for i, c := range cs {
		row := rows[i+1]
		if got, want := row[0], c.Name; got != want {
			t.Errorf("data row %d name = %q, want %q", i, got, want)
		}
		if got, want := row[1], c.Email; got != want {
			t.Errorf("data row %d email = %q, want %q", i, got, want)
		}
	}
	last := rows[n]
	if got, want := last[0], cs[n-1].Name; got != want {
		t.Errorf("last data row name = %q, want %q", got, want)
	}
	if got, want := last[1], cs[n-1].Email; got != want {
		t.Errorf("last data row email = %q, want %q", got, want)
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
