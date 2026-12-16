package main

import (
	"fmt"
	"os"

	"git.um-react.app/um/um-conv/scripts/internal/iconstage"
)

func main() {
	if err := iconstage.Stage("."); err != nil {
		fmt.Fprintf(os.Stderr, "prepare icon: %v\n", err)
		os.Exit(1)
	}
}
