package generator

import (
	"strings"
	"testing"

	"passwordgenerator/internal/charset"
)

func TestGenerateManyBatchFillsEverySlot(t *testing.T) {
	set, err := charset.Build(charset.BuildOptions{
		IncludeUpper:   true,
		IncludeLower:   true,
		IncludeDigits:  true,
		IncludeSymbols: true,
	})
	if err != nil {
		t.Fatalf("charset.Build returned error: %v", err)
	}

	gen := New(set)
	for i := 0; i < 100; i++ {
		passwords, err := gen.GenerateMany(12, 7)
		if err != nil {
			t.Fatalf("GenerateMany returned error: %v", err)
		}
		if len(passwords) != 7 {
			t.Fatalf("expected 7 passwords, got %d", len(passwords))
		}
		for idx, password := range passwords {
			if password == "" {
				t.Fatalf("password %d is empty", idx)
			}
			if len(password) != 12 {
				t.Fatalf("password %d has length %d, want 12", idx, len(password))
			}
			if !strings.ContainsAny(password, charset.UpperLetters) ||
				!strings.ContainsAny(password, charset.LowerLetters) ||
				!strings.ContainsAny(password, charset.Digits) ||
				!strings.ContainsAny(password, charset.Symbols) {
				t.Fatalf("password %d is missing a required character class: %q", idx, password)
			}
		}
	}
}
