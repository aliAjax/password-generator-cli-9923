package output

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWritePasswordsToFileFlushesContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "passwords.txt")
	err := WritePasswordsToFile(path, []string{"alpha", "beta"})
	if err != nil {
		t.Fatalf("WritePasswordsToFile returned error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned error: %v", err)
	}
	if got, want := string(data), "alpha\nbeta\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if strings.Contains(string(data), "password") {
		t.Fatal("file should contain raw passwords only")
	}
}
