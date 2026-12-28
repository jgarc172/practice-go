# Counting Words

This exercise counts words from standard input. Run these commands from the
repository root.

## New Concepts

- `bufio.Scanner` can split input into words with `bufio.ScanWords`.
- A function can accept an `io.Reader` to process input from different sources.
- Standard input makes command-line programs easy to use in pipelines.

Run the tests:

```sh
go test ./wc
```

Build the executable:

```sh
go build -o /tmp/practice-go-wc ./wc
```

Count words in sample input:

```sh
printf 'one two\nthree\n' | go run ./wc
```

The program prints `3`.
