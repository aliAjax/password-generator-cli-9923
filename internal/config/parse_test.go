package config

import (
	"errors"
	"io"
	"testing"
)

func TestParsePositionalArgumentWrapsInvalidArguments(t *testing.T) {
	_, err := Parse([]string{"extra"}, io.Discard)
	if err == nil {
		t.Fatal("expected an error for positional argument")
	}
	if !errors.Is(err, ErrInvalidArguments) {
		t.Fatalf("expected errors.Is(err, ErrInvalidArguments) to be true, got %v", err)
	}
}
