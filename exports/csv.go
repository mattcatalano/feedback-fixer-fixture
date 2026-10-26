// Package exports renders contacts for download from the export page.
package exports

import (
	"encoding/csv"
	"fmt"
	"io"

	"github.com/mattcatalano/feedback-fixer-fixture/contacts"
)

var header = []string{"name", "email", "phone", "zip", "city", "state"}

// ExportCSV writes one header row and one row per contact. Phones are
// normalized to ten digits when possible; city and state come from the
// contact's ZIP code.
func ExportCSV(w io.Writer, cs []contacts.Contact) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, c := range cs {
		phone, err := contacts.NormalizePhone(c.Phone)
		if err != nil {
			phone = c.Phone
		}
		city, state, ok := LookupCity(c.Zip)
		if !ok {
			return fmt.Errorf("exports: no city on record for ZIP %q", c.Zip)
		}
		if err := cw.Write([]string{c.Name, c.Email, phone, c.Zip, city, state}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
