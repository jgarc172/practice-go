# Reading an HTTP Response

This exercise sends an HTTP `HEAD` request to a TCP address and prints the
response. It is not a full HTTP client and does not use HTTPS.

## New Concepts

- `net.Dial` opens a TCP connection to an address.
- HTTP is a text protocol sent over a network connection.
- `defer` is useful for closing a connection when a function returns.

Run the package tests:

```sh
go test ./head
```

There are currently no test files for this exercise, so this command only
checks that the package builds.

Build the executable:

```sh
go build -o /tmp/practice-go-head ./head
```

To try it locally, start a simple HTTP server in one terminal:

```sh
python3 -m http.server --bind 127.0.0.1 8000
```

In another terminal, from the repository root, send the request:

```sh
go run ./head localhost:8000
```

Stop the Python server with Ctrl+C when finished.
