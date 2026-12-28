# TCP Client and Shell Server

This exercise contains a TCP client and server. The server starts Bash for
connecting clients and currently listens on all network interfaces without
authentication. **Do not run the server on a shared or network-accessible
machine.** It must be secured and restricted to a trusted local environment
before it is safe to launch.

## New Concepts

- `net.Listen` accepts incoming TCP connections; `net.Dial` opens a client
  connection.
- Goroutines allow the server to handle multiple connections.
- A PTY connects each client connection to a shell process.
- Network services need authentication and careful access restrictions.

There are no automated test files for this exercise. Check that both packages
compile:

```sh
go test ./tcp-clientserver/...
```

Build the server and client:

```sh
go build -o /tmp/practice-go-tcp-server ./tcp-clientserver/server
go build -o /tmp/practice-go-tcp-client ./tcp-clientserver/client
```

No run command is included because starting the current server would expose an
unauthenticated shell to any machine that can connect to it.
