# Using an External Module

This exercise is a package, not an executable: it has no `main` function, so
it cannot be run with `go run`. It imports the `rsc.io/quote` module.

## New Concepts

- `import` makes declarations from another package available.
- Go modules record external dependencies.
- Exported functions and tests use names beginning with a capital letter.

Run its test:

```sh
go test ./hello-modules
```

Build the package:

```sh
go build ./hello-modules
```

The test calls `Hello` and checks its greeting. The test sets an English locale
so the expected greeting does not depend on the machine running it.
