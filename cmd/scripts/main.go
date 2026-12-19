package main

import (
	"errors"
	"os"

	"github.com/scripts-cli/internal/scripts"
)

func main() {
	if err := Execute(); err != nil {
		var exitErr *scripts.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
