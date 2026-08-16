package generator

import (
	"strings"
	"testing"

	"passwordgenerator/internal/charset"
)

func TestGenerateIncludesEverySelectedCategory(t *testing.T) {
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
		password, err := gen.Generate(8)
		if err != nil {
			t.Fatalf("Generate returned error: %v", err)
		}
		if !strings.ContainsAny(password, charset.UpperLetters) {
			t.Fatalf("password %q has no uppercase letter", password)
		}
		if !strings.ContainsAny(password, charset.LowerLetters) {
			t.Fatalf("password %q has no lowercase letter", password)
		}
		if !strings.ContainsAny(password, charset.Digits) {
			t.Fatalf("password %q has no digit", password)
		}
		if !strings.ContainsAny(password, charset.Symbols) {
			t.Fatalf("password %q has no symbol", password)
		}
	}
}

func TestGenerateManyCount(t *testing.T) {
	set, err := charset.Build(charset.BuildOptions{
		IncludeUpper: true,
		IncludeLower: true,
	})
	if err != nil {
		t.Fatalf("charset.Build returned error: %v", err)
	}

	passwords, err := New(set).GenerateMany(10, 5)
	if err != nil {
		t.Fatalf("GenerateMany returned error: %v", err)
	}
	if len(passwords) != 5 {
		t.Fatalf("expected 5 passwords, got %d", len(passwords))
	}
	for _, password := range passwords {
		if len(password) != 10 {
			t.Fatalf("expected length 10, got %d for %q", len(password), password)
		}
	}
}
