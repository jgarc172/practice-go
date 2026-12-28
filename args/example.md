# Command-Line Arguments

This exercise reads exactly two arguments and prints them. Run the following
commands from the repository root.

## New Concepts

- `os.Args` is a slice containing the program name and command-line arguments.
- `len` and slice indexes help validate and access arguments.
- Passing an `io.Writer` lets a function write output without depending on the
  terminal.
- A `bytes.Buffer` makes it easy to check that output in a test.

Test the argument-handling examples:

```sh
go test ./args
```

Build the executable:

```sh
go build -o /tmp/practice-go-args ./args
```

Run it with two arguments:

```sh
go run ./args first second
```

The program prints the first and second arguments. Try omitting an argument or
adding a third to see its error message.
