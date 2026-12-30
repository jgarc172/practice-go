package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	Echo(os.Stdin, os.Stdout)
}

// Echo writes "Enter text: " to w, then reads one line from r and writes it
// to w. If r ends without a newline, the remaining text is written.
func Echo(r io.Reader, w io.Writer) {
	reader := bufio.NewReader(r)
	fmt.Fprint(w, "Enter text: ")
	text, _ := reader.ReadString('\n')
	fmt.Fprint(w, text)
}
