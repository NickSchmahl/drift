package world

import "fmt"

// Error is a rule violation. The provider turns it into a diagnostic: Summary as title, Detail as text.
type Error struct {
	Code    string `json:"code"`
	Status  int    `json:"-"`
	Summary string `json:"summary"`
	Detail  string `json:"detail,omitempty"`
	Field   string `json:"field,omitempty"`
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return e.Summary
	}
	return e.Summary + ": " + e.Detail
}

func errNotFound(id string) *Error {
	return &Error{Code: "not_found", Status: 404, Summary: "Nicht gefunden", Detail: fmt.Sprintf("Es gibt kein Objekt %s.", id)}
}

func invalid(field, detail string) *Error {
	return &Error{Code: "invalid", Status: 400, Summary: "Ungültiger Wert für " + field, Detail: detail, Field: field}
}
