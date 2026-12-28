# Running grep in a Pseudo-Terminal

This exercise starts the `grep` command in a pseudo-terminal, sends it sample
lines, and prints the matching line. It requires `grep` to be installed.

## New Concepts

- `os/exec` starts an external program.
- A pseudo-terminal (PTY) connects a process to terminal-like input and output.
- A goroutine can send input while the main function copies process output.

There are no automated test files for this interactive process example. Run
the test command to check that the package builds:

```sh
go test ./pty-grep
```

Build the executable:

```sh
go build -o /tmp/practice-go-pty-grep ./pty-grep
```

Run it:

```sh
go run ./pty-grep
```

It sends three lines to `grep`. The pseudo-terminal echoes those lines, and
`grep` writes the matching line again.
