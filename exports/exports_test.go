package exports

import (
	"bytes"
	"encoding/csv"
	"io"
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

// Regression test: ExportCSV used to loop over len(cs)-1 and silently drop
// the final contact.
func TestExportCSVIncludesLastContact(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "First", Email: "first@example.com", Phone: "5551112222", Zip: "10001"},
		{Name: "Last", Email: "last@example.com", Phone: "5553334444", Zip: "60601"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "First") {
		t.Errorf("export missing first contact:\n%s", out)
	}
	if !strings.Contains(out, "Last") {
		t.Errorf("export missing last contact:\n%s", out)
	}
}

func TestExportCSVRowCountMatchesContacts(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "A", Zip: "10001"},
		{Name: "B", Zip: "02108"},
		{Name: "C", Zip: "33101"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(&buf)
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(rows), len(cs)+1; got != want {
		t.Errorf("ExportCSV wrote %d rows (incl. header), want %d", got, want)
	}
}

func TestExportCSVFillsCityStateFromZip(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Known", Zip: "10001"},   // New York, NY
		{Name: "Unknown", Zip: "00000"}, // not in table: city/state left empty
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(&buf)
	if _, err := r.Read(); err != nil { // header
		t.Fatal(err)
	}
	known, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := known[4], "New York"; got != want {
		t.Errorf("city = %q, want %q", got, want)
	}
	if got, want := known[5], "NY"; got != want {
		t.Errorf("state = %q, want %q", got, want)
	}
	unknown, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if unknown[4] != "" || unknown[5] != "" {
		t.Errorf("unknown ZIP produced city/state %q/%q, want empty", unknown[4], unknown[5])
	}
	if _, err := r.Read(); err != io.EOF {
		t.Errorf("expected EOF after %d contacts, got %v", len(cs), err)
	}
}

func TestExportCSVNormalizesPhone(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Fmt", Phone: "(555) 123-4567"},
		{Name: "Country", Phone: "+1 555 123 4567"},
		{Name: "Raw", Phone: "not-a-phone"}, // left as-is when normalization fails
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	r := csv.NewReader(&buf)
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rows[1][2], "5551234567"; got != want {
		t.Errorf("formatted phone = %q, want %q", got, want)
	}
	if got, want := rows[2][2], "5551234567"; got != want {
		t.Errorf("+1 phone = %q, want %q", got, want)
	}
	if got, want := rows[3][2], "not-a-phone"; got != want {
		t.Errorf("un-normalizable phone = %q, want raw %q", got, want)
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
