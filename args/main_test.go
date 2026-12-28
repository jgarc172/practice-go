package main

import (
	"bytes"
	"testing"
)

func TestArgs(t *testing.T) {
	testCases := []struct {
		name        string
		programArgs []string
		want        string
	}{
		{
			name:        "two arguments",
			programArgs: []string{"args", "one", "two"},
			want:        "first argument: one\nsecond argument: two\n",
		},
		{
			name:        "no arguments",
			programArgs: []string{"args"},
			want:        "error: two arguments not provided\n",
		},
		{
			name:        "only one argument",
			programArgs: []string{"args", "one"},
			want:        "error: two arguments not provided\n",
		},
		{
			name:        "too many arguments",
			programArgs: []string{"args", "one", "two", "three"},
			want:        "error: two arguments not provided\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer

			args(tc.programArgs, &output)

			if got := output.String(); got != tc.want {
				t.Errorf("args() = %q, want %q", got, tc.want)
			}
		})
	}
}
