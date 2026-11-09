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

func TestExportCSVWritesAllContacts(t *testing.T) {
	cases := []struct {
		name string
		n    int
	}{
		{"one contact", 1},
		{"214 contacts", 214},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cs := make([]contacts.Contact, tc.n)
			for i := range cs {
				cs[i] = contacts.Contact{
					Name:  fmt.Sprintf("Contact %03d", i),
					Email: fmt.Sprintf("contact%03d@example.com", i),
					Phone: "555-123-4567",
					Zip:   "10001",
				}
			}

			var buf bytes.Buffer
			if err := ExportCSV(&buf, cs); err != nil {
				t.Fatal(err)
			}
			records, err := csv.NewReader(&buf).ReadAll()
			if err != nil {
				t.Fatal(err)
			}

			if got, want := len(records), tc.n+1; got != want {
				t.Fatalf("got %d records, want %d (header + %d data rows)", got, want, tc.n)
			}
			for i, c := range cs {
				row := records[i+1]
				if row[0] != c.Name || row[1] != c.Email {
					t.Errorf("data row %d = %q, %q; want %q, %q (input order)", i, row[0], row[1], c.Name, c.Email)
				}
			}

			last := records[len(records)-1]
			wantLast := cs[len(cs)-1]
			if last[0] != wantLast.Name || last[1] != wantLast.Email {
				t.Errorf("last data row = %q, %q; want final contact %q, %q",
					last[0], last[1], wantLast.Name, wantLast.Email)
			}
		})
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
