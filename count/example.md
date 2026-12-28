# Counting Words or Lines

By default, this exercise counts words from standard input. The `-l` option
counts lines instead. Run these commands from the repository root.

Run the tests:

```sh
go test ./count
```

Build the executable:

```sh
go build -o /tmp/practice-go-count ./count
```

Count words:

```sh
printf 'one two\nthree\n' | go run ./count
```

Count lines:

```sh
printf 'one two\nthree\n' | go run ./count -l
```

The commands print `3` words and `2` lines, respectively.
