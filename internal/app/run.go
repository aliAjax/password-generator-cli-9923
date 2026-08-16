package app

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"passwordgenerator/internal/charset"
	"passwordgenerator/internal/config"
	"passwordgenerator/internal/generator"
	"passwordgenerator/internal/output"
	"passwordgenerator/internal/validate"
)

// Run parses arguments, generates passwords, and writes them to stdout.
// The return value is suitable for os.Exit.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := config.Parse(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n\n", err)
		config.WriteUsage(stderr)
		return 2
	}

	if err := validate.Options(*opts); err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 2
	}

	set, err := charset.Build(charset.BuildOptions{
		IncludeUpper:     opts.Upper,
		IncludeLower:     opts.Lower,
		IncludeDigits:    opts.Digits,
		IncludeSymbols:   opts.Symbols,
		ExcludeAmbiguous: opts.ExcludeAmbiguous,
	})
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 2
	}

	passwords, err := generator.New(set).GenerateMany(opts.Length, opts.Count)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 2
	}

	if opts.Output != "" {
		if err := output.WritePasswordsToFile(opts.Output, passwords); err != nil {
			fmt.Fprintf(stderr, "Error: write output: %v\n", err)
			return 1
		}
		return 0
	}

	if err := output.WritePasswords(stdout, passwords); err != nil {
		fmt.Fprintf(stderr, "Error: write output: %v\n", err)
		return 1
	}

	return 0
}
