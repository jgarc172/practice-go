package main

import (
	"fmt"
	"io"
	"os"
)

// args enforces use of two arguments
// ex: go run . one two
func main() {
	args(os.Args, os.Stdout)
}

// args writes a message for exactly two command-line arguments.
// Receiving a writer as an argument makes the output easy to test.
func args(programArgs []string, w io.Writer) {
	if len(programArgs) != 3 {
		fmt.Fprintln(w, "error: two arguments not provided")
		return
	}

	fmt.Fprintf(w, "first argument: %s\n", programArgs[1])
	fmt.Fprintf(w, "second argument: %s\n", programArgs[2])
}
