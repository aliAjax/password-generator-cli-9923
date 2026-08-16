package output

import (
	"fmt"
	"io"
)

// WritePasswords writes one password per line without persisting anything.
func WritePasswords(w io.Writer, passwords []string) error {
	for _, password := range passwords {
		if _, err := fmt.Fprintln(w, password); err != nil {
			return err
		}
	}
	return nil
}
