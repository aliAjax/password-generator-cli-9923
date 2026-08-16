package config

const (
	DefaultLength = 16
	DefaultCount  = 1
)

// Options holds all user-controlled settings parsed from the command line.
type Options struct {
	Length           int
	Count            int
	Output           string
	Upper            bool
	Lower            bool
	Digits           bool
	Symbols          bool
	ExcludeAmbiguous bool
}
