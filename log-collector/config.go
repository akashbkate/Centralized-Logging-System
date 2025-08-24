package main

import (
	"regexp"
	"runtime"
)

// Config contains runtime settings for the collector. Adjust listen address,
// queue size and worker count here.
type Config struct {
	ListenAddr  string
	QueueSize   int
	WorkerCount int
}

// DefaultConfig returns a sensible default configuration. Services can override
// these using environment variables or a future config file.
func DefaultConfig() *Config {
	return &Config{
		ListenAddr:  ":9002", // container/local listening port for collector
		QueueSize:   100,
		WorkerCount: runtime.NumCPU(),
	}
}

// RawMsg is the transport-level structure expected from clients; collector
// expects messages as JSON objects with a `message` string field.
type RawMsg struct {
	Message string `json:"message"`
}

// Parsed is the internal representation after parsing/enrichment. This is
// what's forwarded to the central log-server.
type Parsed struct {
	Timestamp     string `json:"timestamp"`
	EventCategory string `json:"event.category"`
	EventSource   string `json:"event.source.type"`
	Username      string `json:"username"`
	Hostname      string `json:"hostname"`
	Severity      string `json:"severity"`
	RawMessage    string `json:"raw.message"`
	IsBlacklisted bool   `json:"is.blacklisted"`
}

// Common regex used by the parser to extract severity and host/timestamp
var (
	severityRe = regexp.MustCompile(`<([0-9]+)>`)
	hostTimeRe = regexp.MustCompile(`^<\d+>\s+(\S+)\s+(\S+)\s+(.*)$`)
)

// A small hardcoded blacklist used for enrichment. Replace with dynamic
// configuration (file or API) if needed.
var blacklist = map[string]bool{"baduser": true, "Guest": true, "192.168.1.100": true, "root": true}
