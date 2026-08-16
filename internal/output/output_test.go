package output

import (
	"bytes"
	"strings"
	"testing"
)

func TestWritePasswords(t *testing.T) {
	var buffer bytes.Buffer
	if err := WritePasswords(&buffer, []string{"abc", "def"}); err != nil {
		t.Fatalf("WritePasswords returned error: %v", err)
	}
	if got, want := buffer.String(), "abc\ndef\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if strings.Contains(buffer.String(), "password") {
		t.Fatal("output should contain raw passwords only")
	}
}
