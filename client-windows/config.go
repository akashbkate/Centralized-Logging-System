package main

type ClientConfig struct {
	CollectorAddr string
	MinDelayMs    int
	MaxDelayMs    int
}

func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{CollectorAddr: "localhost:9002", MinDelayMs: 1100, MaxDelayMs: 2000}
}
