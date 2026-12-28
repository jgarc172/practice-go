# Minimum Package

This exercise contains a package named `hello`, but it does not contain a
`main` function. A package cannot be run directly.

## New Concepts

- A package groups Go source files under one package name.
- A library package can be built and tested, but needs a `main` function to run.

Run these commands from the repository root, in this order:

```sh
go test ./minimum-package
go build ./minimum-package
```

The test command confirms that Go recognizes the package, even though it has no
test files:

```text
?   github.com/jgarc172/practice-go/minimum-package [no test files]
```

Do not run this package with `go run`: it has no `main` function.
