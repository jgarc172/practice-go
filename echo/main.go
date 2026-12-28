package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	echo(os.Stdin, os.Stdout)
}

func echo(r io.Reader, w io.Writer) {
	reader := bufio.NewReader(r)
	fmt.Fprint(w, "Enter text: ")
	text, _ := reader.ReadString('\n')
	fmt.Fprint(w, text)
}
