package generator

import "testing"

func TestDeduplicatePasswordsPreservesOrderAndLength(t *testing.T) {
	input := []string{"alpha", "beta", "gamma", "alpha", "delta"}
	got := deduplicatePasswords(input)
	want := []string{"alpha", "beta", "gamma", "delta"}
	if len(got) != len(want) {
		t.Fatalf("expected %d entries, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entry %d = %q, want %q", i, got[i], want[i])
		}
	}
}
