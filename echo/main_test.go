package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestEcho(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{name: "line", input: "hello\n", want: "Enter text: hello\n"},
		{name: "empty", input: "", want: "Enter text: "},
		{name: "no newline", input: "hello", want: "Enter text: hello"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			echo(strings.NewReader(tc.input), &output)

			if got := output.String(); got != tc.want {
				t.Errorf("echo() = %q, want %q", got, tc.want)
			}
		})
	}
}
