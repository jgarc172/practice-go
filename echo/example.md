# Echoing a Line

This exercise prompts for one line of text and writes it back. Run these
commands from the repository root.

Run the tests for ordinary input, empty input, and input without a newline:

```sh
go test ./echo
```

Build the executable:

```sh
go build -o /tmp/practice-go-echo ./echo
```

Provide a line of input:

```sh
printf 'Hello, Go!\n' | go run ./echo
```

The program prints a prompt followed by the line.
