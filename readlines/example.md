# Reading Input One Line at a Time

This exercise reads each line with a buffered reader and writes it to standard
output. Run these commands from the repository root.

Run the tests:

```sh
go test ./readlines
```

Build the executable:

```sh
go build -o /tmp/practice-go-readlines ./readlines
```

Provide sample input:

```sh
printf 'first line\nsecond line\n' | go run ./readlines
```

The program writes each line as it reads it, including a final line that does
not end in a newline.
