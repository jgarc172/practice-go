# Getting and Changing the Working Directory

This exercise prints the process's current working directory, changes it to the
filesystem root (`/`), and prints the new directory. The change only affects
this program process.

## New Concepts

- `os.Getwd` reads the current working directory.
- `os.Chdir` changes the working directory for the current process.
- Operating-system operations can fail, so their returned errors need checking.

There are no automated test files for this exercise. Run the test command to
check that the package builds:

```sh
go test ./wd
```

Build the executable:

```sh
go build -o /tmp/practice-go-wd ./wd
```

Run it:

```sh
go run ./wd
```
