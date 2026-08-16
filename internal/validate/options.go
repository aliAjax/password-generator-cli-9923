package validate

import (
	"fmt"

	"passwordgenerator/internal/config"
)

// Options validates parsed command-line options.
func Options(opts config.Options) error {
	if opts.Length < 1 {
		return config.WrapValidationError("length", "must be at least 1", nil)
	}
	if opts.Count < 1 {
		return config.WrapValidationError("count", "must be at least 1", nil)
	}

	selected := selectedCategoryCount(opts)
	if selected == 0 {
		return fmt.Errorf("at least one character class must be enabled")
	}
	if opts.Length < selected {
		return config.WrapValidationError("length", fmt.Sprintf(
			"length %d is too short to include all %d selected character classes",
			opts.Length,
			selected,
		), nil)
	}

	return nil
}

func selectedCategoryCount(opts config.Options) int {
	count := 0
	if opts.Upper {
		count++
	}
	if opts.Lower {
		count++
	}
	if opts.Digits {
		count++
	}
	if opts.Symbols {
		count++
	}
	return count
}
