# Reading All Input

This exercise reads all of standard input into memory before writing it to
standard output. Run these commands from the repository root.

## New Concepts

- `io.ReadAll` reads a reader until the end of its input.
- Reading everything first uses memory proportional to the input size.
- Passing readers and writers to a helper function makes I/O behavior testable.

Run the tests:

```sh
go test ./readall
```

Build the executable:

```sh
go build -o /tmp/practice-go-readall ./readall
```

Provide sample input:

```sh
printf 'first line\nsecond line\n' | go run ./readall
```

The output is the input unchanged. Unlike a streaming copy, this approach holds
all input in memory before writing any output.
