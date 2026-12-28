# Reading Fixed-Size Byte Chunks

This exercise reads input in chunks of up to 16 bytes and writes each chunk to
standard output. Run these commands from the repository root.

## New Concepts

- A byte slice stores the data being read.
- `io.Reader.Read` returns both a byte count and an error; a read can return
  fewer bytes than the buffer can hold.
- Check the byte count before using the buffer contents.

Run the tests:

```sh
go test ./readbytes
```

Build the executable:

```sh
go build -o /tmp/practice-go-readbytes ./readbytes
```

Provide sample input:

```sh
printf 'sample input\n' | go run ./readbytes
```

The output matches the input. The chunk size limits each read, not the total
amount of input.
