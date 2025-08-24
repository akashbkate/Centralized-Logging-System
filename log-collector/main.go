package main

import (
	"fmt"
)

// log-collector main: initialize configuration, start worker pool, then
// start listening for incoming TCP client connections. Incoming newline-
// delimited JSON messages are pushed into the jobs channel for processing.
func main() {
	fmt.Println("log-collector starting")
	cfg := DefaultConfig()
	jobs := make(chan []byte, cfg.QueueSize)

	// start workers that process parsed messages concurrently
	StartWorkers(cfg.WorkerCount, jobs)

	// start TCP server (accept and push to jobs)
	if err := StartServer(cfg.ListenAddr, jobs); err != nil {
		fmt.Println("server error:", err)
	}
}
