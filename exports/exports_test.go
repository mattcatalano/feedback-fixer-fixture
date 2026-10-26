package exports

import (
	"bytes"
	"testing"

	"github.com/mattcatalano/feedback-fixer-fixture/contacts"
)

func TestExportCSVAllContacts(t *testing.T) {
	cs := []contacts.Contact{
		{Name: "Ada Lovelace", Email: "ada@example.com", Phone: "(555) 123-4567", Zip: "10001"},
		{Name: "Grace Hopper", Email: "grace@example.com", Phone: "+1 202 555 0187", Zip: "60601"},
		{Name: "Katherine Johnson", Email: "katherine@example.com", Phone: "999-999-9999", Zip: "99999"},
	}
	var buf bytes.Buffer
	if err := ExportCSV(&buf, cs); err != nil {
		t.Fatal(err)
	}
	want := "name,email,phone,zip,city,state\n" +
		"Ada Lovelace,ada@example.com,5551234567,10001,New York,NY\n" +
		"Grace Hopper,grace@example.com,2025550187,60601,Chicago,IL\n" +
		"Katherine Johnson,katherine@example.com,9999999999,99999,,\n"
	if got := buf.String(); got != want {
		t.Errorf("ExportCSV output mismatch\ngot:\n%s\nwant:\n%s", got, want)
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
