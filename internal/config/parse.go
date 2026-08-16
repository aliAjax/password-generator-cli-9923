package config

import (
	"flag"
	"fmt"
	"io"
)

const usageText = `Usage:
  password-generator [options]

Generate cryptographically secure random passwords to stdout.

Options:
  -l, --length int          password length (default 16)
  -n, --count int           number of passwords to generate (default 1)
      --output string        write passwords to a file instead of stdout
      --upper               include uppercase letters
      --lower               include lowercase letters
      --digits              include digits
      --symbols             include symbols
      --exclude-ambiguous   exclude ambiguous characters: I l 1 O 0 o
  -h, --help                show this help

If none of --upper, --lower, --digits, and --symbols is specified, all four
character classes are enabled. Each selected class is guaranteed to appear at
least once in every generated password.
`

// Parse builds and parses the CLI flag set.
func Parse(args []string, stderr io.Writer) (*Options, error) {
	opts := &Options{
		Length: DefaultLength,
		Count:  DefaultCount,
	}

	fs := flag.NewFlagSet("password-generator", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = io.WriteString(stderr, usageText)
	}

	fs.IntVar(&opts.Length, "l", opts.Length, "password length")
	fs.IntVar(&opts.Length, "length", opts.Length, "password length")
	fs.IntVar(&opts.Count, "n", opts.Count, "number of passwords")
	fs.IntVar(&opts.Count, "count", opts.Count, "number of passwords")
	fs.StringVar(&opts.Output, "output", "", "write passwords to a file instead of stdout")
	fs.BoolVar(&opts.Upper, "upper", false, "include uppercase letters")
	fs.BoolVar(&opts.Lower, "lower", false, "include lowercase letters")
	fs.BoolVar(&opts.Digits, "digits", false, "include digits")
	fs.BoolVar(&opts.Symbols, "symbols", false, "include symbols")
	fs.BoolVar(&opts.ExcludeAmbiguous, "exclude-ambiguous", false, "exclude ambiguous characters")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("unexpected positional argument %q", fs.Arg(0))
	}

	if !opts.Upper && !opts.Lower && !opts.Digits && !opts.Symbols {
		opts.Upper = true
		opts.Lower = true
		opts.Digits = true
		opts.Symbols = true
	}

	return opts, nil
}

// WriteUsage writes the command help text.
func WriteUsage(w io.Writer) {
	_, _ = io.WriteString(w, usageText)
}
