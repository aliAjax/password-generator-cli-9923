package validate

import (
	"fmt"

	"passwordgenerator/internal/config"
)

// Options validates parsed command-line options.
func Options(opts config.Options) error {
	if opts.Length < 1 {
		return fmt.Errorf("length must be at least 1")
	}
	if opts.Count < 1 {
		return fmt.Errorf("count must be at least 1")
	}

	selected := selectedCategoryCount(opts)
	if selected == 0 {
		return fmt.Errorf("at least one character class must be enabled")
	}
	if opts.Length < selected {
		return fmt.Errorf(
			"length %d is too short to include all %d selected character classes",
			opts.Length,
			selected,
		)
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
