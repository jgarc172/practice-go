# Scanning Input One Line at a Time

This exercise uses `bufio.Scanner` to read and write input line by line. Run
these commands from the repository root.

## New Concepts

- `bufio.Scanner` reads input as a sequence of tokens.
- `Scan` advances to the next token, and `Text` returns the current token.
- The default scanner token size is limited.

Run the tests:

```sh
go test ./scanlines
```

Build the executable:

```sh
go build -o /tmp/practice-go-scanlines ./scanlines
```

Provide sample input:

```sh
printf 'first line\nsecond line\n' | go run ./scanlines
```

The output contains the same lines. `bufio.Scanner` is convenient for line-based
input, and by default it limits the size of an individual token.
