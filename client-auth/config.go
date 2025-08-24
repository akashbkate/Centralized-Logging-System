package main

type ClientConfig struct {
	CollectorAddr string
	MinDelayMs    int
	MaxDelayMs    int
}

func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{CollectorAddr: "localhost:9002", MinDelayMs: 900, MaxDelayMs: 1500}
}
