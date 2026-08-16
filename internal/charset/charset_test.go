package charset

import "testing"

func TestBuildAllCategories(t *testing.T) {
	set, err := Build(BuildOptions{
		IncludeUpper:   true,
		IncludeLower:   true,
		IncludeDigits:  true,
		IncludeSymbols: true,
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if len(set.Categories()) != 4 {
		t.Fatalf("expected 4 categories, got %d", len(set.Categories()))
	}
	if set.Combined() == "" {
		t.Fatal("combined character set is empty")
	}
}

func TestBuildExcludesAmbiguousCharacters(t *testing.T) {
	set, err := Build(BuildOptions{
		IncludeUpper:     true,
		IncludeLower:     true,
		IncludeDigits:    true,
		IncludeSymbols:   true,
		ExcludeAmbiguous: true,
	})
	if err != nil {
		t.Fatalf("Build returned error: %v", err)
	}
	if containsAny(set.Combined(), AmbiguousCharacters) {
		t.Fatalf("combined set still contains ambiguous characters: %q", set.Combined())
	}
}

func TestBuildRequiresCategory(t *testing.T) {
	if _, err := Build(BuildOptions{}); err == nil {
		t.Fatal("Build with no categories should return an error")
	}
}

func containsAny(source, chars string) bool {
	seen := map[rune]bool{}
	for _, r := range chars {
		seen[r] = true
	}
	for _, r := range source {
		if seen[r] {
			return true
		}
	}
	return false
}
