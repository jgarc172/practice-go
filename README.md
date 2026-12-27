# practice-go

A collection of small Go exercises covering the standard library, modules,
command-line programs, I/O, process control, PTYs, TCP networking, and basic
testing.

## Requirements

- Go 1.27 or newer

## Run the tests

```sh
go test ./...
```

Run all formatting, test, and vet checks:

```sh
make check
```

## Run an exercise

```sh
go run ./copy
```

Each directory containing a `main.go` is an independent executable.
