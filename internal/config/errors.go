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

// AsOptionError reports whether err contains an OptionError.
func AsOptionError(err error) (*OptionError, bool) {
	var target *OptionError
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

// ErrValidation identifies errors returned by the option validation layer.
var ErrValidation = errors.New("validation failed")

type ValidationError struct {
	Field  string
	Reason string
	Err    error
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Reason
	}
	return fmt.Sprintf("%s %s", e.Field, e.Reason)
}

func (e *ValidationError) Unwrap() error {
	if e.Err != nil {
		return e.Err
	}
	return ErrValidation
}

func WrapValidationError(field, reason string, err error) error {
	return &ValidationError{Field: field, Reason: reason, Err: err}
}

func AsValidationError(err error) (*ValidationError, bool) {
	var target *ValidationError
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

func IsInvalidArguments(err error) bool {
	return errors.Is(err, ErrInvalidArguments)
}

func FormatUserError(err error) string {
	if optionErr, ok := AsOptionError(err); ok {
		return optionErr.Error()
	}
	if validationErr, ok := AsValidationError(err); ok {
		return validationErr.Error()
	}
	return err.Error()
}
