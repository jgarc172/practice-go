# Connecting a Terminal to a Shell

This exercise starts Bash inside a pseudo-terminal and connects it to the
current terminal. It is intended for an interactive Unix-like terminal with
Bash installed.

## New Concepts

- A pseudo-terminal gives a child process a terminal interface.
- `golang.org/x/term` switches the current terminal to raw mode and restores
  its previous state.
- Goroutines can copy input and output at the same time.

There are no automated test files for this interactive terminal example. Run
the test command to check that the package builds:

```sh
go test ./pty-shell
```

Build the executable:

```sh
go build -o /tmp/practice-go-pty-shell ./pty-shell
```

Run it in a real terminal (not a non-interactive pipe):

```sh
go run ./pty-shell
```

Type shell commands at the prompt. Enter `exit` to leave Bash and return to the
original terminal.
