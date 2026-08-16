package validate

import (
	"testing"

	"passwordgenerator/internal/config"
)

func TestValidOptions(t *testing.T) {
	opts := config.Options{
		Length: 12,
		Count:  2,
		Upper:  true,
		Lower:  true,
		Digits: true,
	}
	if err := Options(opts); err != nil {
		t.Fatalf("valid options rejected: %v", err)
	}
}

func TestLengthMustCoverSelectedCategories(t *testing.T) {
	opts := config.Options{
		Length:  2,
		Count:   1,
		Upper:   true,
		Lower:   true,
		Digits:  true,
		Symbols: true,
	}
	if err := Options(opts); err == nil {
		t.Fatal("expected length-too-short error")
	}
}

func TestCountMustBePositive(t *testing.T) {
	opts := config.Options{
		Length: 12,
		Count:  0,
		Upper:  true,
	}
	if err := Options(opts); err == nil {
		t.Fatal("expected non-positive count error")
	}
}
