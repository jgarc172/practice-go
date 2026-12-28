# Minimum Program

This exercise contains a Go program with an empty `main` function. It can be
run directly, but it produces no output.

Run these commands from the repository root, in this order:

```sh
go test ./minimum-program
go build ./minimum-program
go run ./minimum-program
```

The test command succeeds because the package has no test files. The build
creates a temporary build result, and `go run` executes the package without
creating a separate executable file.

To keep the exercise clean, remove build artifacts:

```sh
go clean ./minimum-program
```
