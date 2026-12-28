# Counting Words

This exercise counts words from standard input. Run these commands from the
repository root.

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
