# Minimum Program

This exercise contains a Go program with an empty `main` function. It can be
run directly, but it produces no output.

## New Concepts

- `package main` and the `main` function define an executable program.
- `go run` runs a program; `go build` compiles it into an executable.

Run these commands from the repository root, in this order:

```sh
go test ./minimum-program
go build -o /tmp/practice-go-minimum-program ./minimum-program
go run ./minimum-program
```

The test command succeeds because the package has no test files. The build
creates an executable in `/tmp`, and `go run` executes the package directly.
