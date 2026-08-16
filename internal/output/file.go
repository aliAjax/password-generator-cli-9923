package output

import (
	"bufio"
	"fmt"
	"os"
)

func WritePasswordsToFile(path string, passwords []string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	writer := bufio.NewWriter(file)
	writeErr := writeLines(writer, passwords)
	if flushErr := writer.Flush(); writeErr == nil && flushErr != nil {
		writeErr = flushErr
	}
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return nil
}

func writeLines(writer *bufio.Writer, passwords []string) error {
	for _, password := range passwords {
		if _, err := fmt.Fprintln(writer, password); err != nil {
			return err
		}
	}
	return nil
}
