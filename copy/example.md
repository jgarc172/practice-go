# Copying Input

This exercise copies everything from standard input to standard output. Run
these commands from the repository root.

## New Concepts

- `io.Reader` and `io.Writer` are interfaces for reading and writing data.
- `io.Copy` transfers data from a reader to a writer.
- Standard input and output can be connected to other commands with a pipe.

Test the copy function:

```sh
go test ./copy
```

Build the executable:

```sh
go build -o /tmp/practice-go-copy ./copy
```

Pass sample input to the program:

```sh
printf 'first line\nsecond line\n' | go run ./copy
```

The input is copied to the output unchanged. You can also try typing
`go run ./copy` and press Ctrl+D when you are finished entering input.
