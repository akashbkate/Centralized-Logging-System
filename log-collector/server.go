package main

import (
	"bufio"
	"fmt"
	"net"
)

// StartServer listens on a TCP address and spawns a goroutine per connection.
// Clients are expected to send newline-delimited JSON messages; each line is
// copied and pushed into the jobs channel for processing by workers.
func StartServer(listen string, jobs chan<- []byte) error {
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	defer ln.Close()
	fmt.Println("listening on", listen)
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}
		go handleConn(conn, jobs)
	}
}

// handleConn reads newline-delimited messages using a scanner. We copy each
// scanned byte slice because the scanner reuses the buffer between calls.
func handleConn(c net.Conn, jobs chan<- []byte) {
	defer c.Close()
	scanner := bufio.NewScanner(c)
	buf := make([]byte, 0, 4096)
	scanner.Buffer(buf, 64*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		data := make([]byte, len(line))
		copy(data, line)
		select {
		case jobs <- data:
		default:
			// If the queue is full we drop messages to keep the server
			// responsive; in production you may want to block or apply
			// backpressure instead.
			fmt.Println("dropping log due to full queue")
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("scanner error:", err)
	}
}
