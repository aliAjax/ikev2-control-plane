package domain

import "fmt"

type Error struct {
	Code  string
	Cause error
}

func (e *Error) Error() string {
	if e.Cause == nil {
		return e.Code
	}
	return fmt.Sprintf("%s: %v", e.Code, e.Cause)
}
func (e *Error) Unwrap() error          { return e.Cause }
func Wrap(code string, err error) error { return &Error{Code: code, Cause: err} }
