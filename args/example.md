# Command-Line Arguments

This exercise reads exactly two arguments and prints them. Run the following
commands from the repository root.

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
