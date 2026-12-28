# Creating a Temporary File

This exercise creates a temporary file in the current directory, prints its
name, and removes it when the program exits.

## New Concepts

- `os.CreateTemp` creates a uniquely named temporary file.
- `defer` schedules cleanup for when the function returns.
- Functions that return errors let a program handle failures explicitly.

There are no automated test files for this exercise. Run the test command to
check that the package builds:

```sh
go test ./tempfile
```

Build the executable:

```sh
go build -o /tmp/practice-go-tempfile ./tempfile
```

Run it:

```sh
go run ./tempfile
```

The printed file name refers to a file that has already been removed by the
time the command finishes.
