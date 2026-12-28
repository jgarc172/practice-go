# Copying Input

This exercise copies everything from standard input to standard output. Run
these commands from the repository root.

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
