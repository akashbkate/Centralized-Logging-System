package main

import (
	"sync"
)

// StartWorkers launches `n` goroutines that read from the jobs channel and
// call `process` for each payload. The WaitGroup is kept in a background
// goroutine since this service runs continuously.
func StartWorkers(n int, jobs <-chan []byte) {
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range jobs {
				process(b)
			}
		}()
	}
	// Keep wg running in background; in this simple program we'll never join
	go func() { wg.Wait() }()
}
