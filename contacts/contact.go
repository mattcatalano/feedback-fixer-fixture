// Package contacts holds the contact model shared by the CRM services.
package contacts

import "strings"

// Contact is one person in an agent's CRM.
type Contact struct {
	Name  string
	Email string
	Phone string
	Zip   string
	Tags  []string
}

// HasTag reports whether the contact carries tag, ignoring case and
// surrounding whitespace.
func (c Contact) HasTag(tag string) bool {
	want := strings.ToLower(strings.TrimSpace(tag))
	for _, t := range c.Tags {
		if strings.ToLower(strings.TrimSpace(t)) == want {
			return true
		}
	}
	return false
}

// FilterByTag returns the contacts carrying tag, in their original order.
func FilterByTag(cs []Contact, tag string) []Contact {
	var out []Contact
	for _, c := range cs {
		if c.HasTag(tag) {
			out = append(out, c)
		}
	}
	return out
}
