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
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, password := range passwords {
		if _, err := fmt.Fprintln(writer, password); err != nil {
			return err
		}
	}
	return nil
}
