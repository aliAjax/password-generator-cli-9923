package config

import (
	"errors"
	"fmt"
)

var ErrInvalidArguments = errors.New("invalid arguments")

type OptionError struct {
	Field  string
	Reason string
	Err    error
}

func (e *OptionError) Error() string {
	if e.Field == "" {
		return e.Reason
	}
	return fmt.Sprintf("%s %s", e.Field, e.Reason)
}

func (e *OptionError) Unwrap() error {
	return e.Err
}

func WrapOptionError(field, reason string, err error) error {
	return &OptionError{Field: field, Reason: reason, Err: err}
}
