package charset

import (
	"fmt"
	"strings"
)

const (
	UpperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	LowerLetters = "abcdefghijklmnopqrstuvwxyz"
	Digits       = "0123456789"
	Symbols      = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

	AmbiguousCharacters = "Il1O0o"
)

// Category identifies one character class available to the generator.
type Category uint8

const (
	CategoryUpper Category = iota + 1
	CategoryLower
	CategoryDigits
	CategorySymbols
)

func (c Category) String() string {
	switch c {
	case CategoryUpper:
		return "upper"
	case CategoryLower:
		return "lower"
	case CategoryDigits:
		return "digits"
	case CategorySymbols:
		return "symbols"
	default:
		return "unknown"
	}
}

// BuildOptions describes which character classes should be included.
type BuildOptions struct {
	IncludeUpper     bool
	IncludeLower     bool
	IncludeDigits    bool
	IncludeSymbols   bool
	ExcludeAmbiguous bool
}

// Set is the immutable character pool used by the generator.
type Set struct {
	categories []Category
	combined   string
	pools      map[Category]string
}

// Build creates a Set from the requested character classes.
func Build(opts BuildOptions) (Set, error) {
	pools := make(map[Category]string)
	var categories []Category

	if opts.IncludeUpper {
		categories = append(categories, CategoryUpper)
		pools[CategoryUpper] = upperLetters(opts.ExcludeAmbiguous)
	}
	if opts.IncludeLower {
		categories = append(categories, CategoryLower)
		pools[CategoryLower] = lowerLetters(opts.ExcludeAmbiguous)
	}
	if opts.IncludeDigits {
		categories = append(categories, CategoryDigits)
		pools[CategoryDigits] = digits(opts.ExcludeAmbiguous)
	}
	if opts.IncludeSymbols {
		categories = append(categories, CategorySymbols)
		pools[CategorySymbols] = Symbols
	}

	if len(categories) == 0 {
		return Set{}, fmt.Errorf("no character class selected")
	}

	combined := make([]string, 0, len(categories))
	for _, category := range categories {
		combined = append(combined, pools[category])
	}

	return Set{
		categories: categories,
		combined:   strings.Join(combined, ""),
		pools:      pools,
	}, nil
}

func (s Set) Categories() []Category {
	return append([]Category(nil), s.categories...)
}

func (s Set) Combined() string {
	return s.combined
}

func (s Set) Pool(category Category) string {
	return s.pools[category]
}

func upperLetters(excludeAmbiguous bool) string {
	if excludeAmbiguous {
		return removeCharacters(UpperLetters, "IO")
	}
	return UpperLetters
}

func lowerLetters(excludeAmbiguous bool) string {
	if excludeAmbiguous {
		return removeCharacters(LowerLetters, "lo")
	}
	return LowerLetters
}

func digits(excludeAmbiguous bool) string {
	if excludeAmbiguous {
		return removeCharacters(Digits, "01")
	}
	return Digits
}

func removeCharacters(source string, unwanted string) string {
	var builder strings.Builder
	for _, r := range source {
		if !strings.ContainsRune(unwanted, r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
