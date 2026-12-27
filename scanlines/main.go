package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

/*
program to copy stdin to stdout with redirection
examples:

	$ go run .
	$ go run . > in.txt
	$ go run . < in.txt > out.txt
*/
func main() {
	scanLines(os.Stdin, os.Stdout)
}

// reads input line by line
// and prints it to output
func scanLines(r io.Reader, w io.Writer) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		_, _ = fmt.Fprintln(w, sc.Text())
	}
}
