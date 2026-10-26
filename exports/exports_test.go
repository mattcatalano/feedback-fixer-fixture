package exports

import (
	"bytes"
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

// TestExportCSVDoesNotSkipLastContact pins the reported bug: the last row
// of an export must not be dropped.
func TestExportCSVDoesNotSkipLastContact(t *testing.T) {
	ana := contacts.Contact{Name: "Ana", Email: "ana@example.com", Phone: "(555) 123-4567", Zip: "10001"}
	bob := contacts.Contact{Name: "Bob", Email: "bob@example.com", Phone: "555-987-6543", Zip: "60601"}

	for _, tt := range []struct {
		name string
		cs   []contacts.Contact
		want string
	}{
		{"single", []contacts.Contact{ana},
			"name,email,phone,zip,city,state\nAna,ana@example.com,5551234567,10001,New York,NY\n"},
		{"multiple", []contacts.Contact{ana, bob},
			"name,email,phone,zip,city,state\nAna,ana@example.com,5551234567,10001,New York,NY\nBob,bob@example.com,5559876543,60601,Chicago,IL\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := ExportCSV(&buf, tt.cs); err != nil {
				t.Fatal(err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("ExportCSV() = %q, want %q", got, tt.want)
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
