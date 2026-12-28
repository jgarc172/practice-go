# Using an External Module

This exercise is a package, not an executable: it has no `main` function, so
it cannot be run with `go run`. It imports the `rsc.io/quote` module.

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
