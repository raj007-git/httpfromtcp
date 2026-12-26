# httpfromtcp

Building an HTTP/1.1 server from scratch in Go, as part of the Boot.dev course.

## Chapter 1: HTTP Streams
- Read a file in 8-byte chunks
- Built full lines across multiple reads
- Used a goroutine and a channel to send lines
- Used defer to close the file and channel

## Chapter 2: TCP
- Built a TCP listener on port 42069 that reads lines from a connection
- Built a UDP sender that sends keyboard input
- Learned that TCP needs a handshake and keeps data in order, while UDP does neither

## How to run
TCP listener:

    go run ./cmd/tcplistener

UDP sender:

    go run ./cmd/udpsender
