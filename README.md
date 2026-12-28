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

## Exercises

Work through these exercises from simplest to most complex:

1. [`minimum-program`](minimum-program/) - Create an empty Go executable.
2. [`minimum-package`](minimum-package/) - Create an empty Go package.
3. [`hello-modules`](hello-modules/) - Use an external module and write a package test.
4. [`echo`](echo/) - Read a line from standard input and print it.
5. [`args`](args/) - Read command-line arguments.
6. [`tempfile`](tempfile/) - Create a temporary file and clean it up.
7. [`wd`](wd/) - Read and change the process working directory.
8. [`copy`](copy/) - Copy data between readers and writers with `io.Copy`.
9. [`readall`](readall/) - Read all input before writing it to output.
10. [`readbytes`](readbytes/) - Read and write fixed-size byte chunks.
11. [`readlines`](readlines/) - Read and write input one line at a time.
12. [`scanlines`](scanlines/) - Scan input line by line with `bufio.Scanner`.
13. [`wc`](wc/) - Count words from standard input.
14. [`count`](count/) - Parse flags and count words or lines.
15. [`todo`](todo/) - Add, complete, delete, save, and load JSON-backed todo items.
16. [`head`](head/) - Send an HTTP request over a TCP connection.
17. [`pty-grep`](pty-grep/) - Run a process through a pseudo-terminal and pipe input to it.
18. [`pty-shell`](pty-shell/) - Attach a raw terminal to an interactive shell in a pseudo-terminal.
19. [`tcp-clientserver`](tcp-clientserver/) - Build a TCP client and server that provide remote shell sessions.

