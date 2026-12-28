# Working with a Todo List

This exercise defines a package for adding, completing, deleting, saving, and
loading todo items. It does not have a command-line `main` function, so it
cannot be run directly.

## New Concepts

- Structs group related fields, and slices hold a list of values.
- Pointer receivers let methods update the list they belong to.
- `encoding/json` converts Go values to and from JSON.
- Files and timestamps are handled with the `os` and `time` packages.

Run the tests:

```sh
go test ./todo
```

Build the package:

```sh
go build ./todo
```

The tests demonstrate using a todo list and saving and loading it as JSON.
