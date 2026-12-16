// Package validacao descreve falhas de campo sem incluir os valores enviados.
package validacao

type Error struct {
	Field, Code, Message string
}

func New(field, code, message string) *Error {
	return &Error{Field: field, Code: code, Message: message}
}

func (e *Error) Error() string { return e.Message }
