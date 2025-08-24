package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// parser: transforms raw transport messages into Parsed objects. This file
// contains parsing heuristics and enrichment (blacklist marking).
var userRe = regexp.MustCompile(`user(?:name)?[:=\s]+([A-Za-z0-9_@.-]+)`)
var userRe2 = regexp.MustCompile(`Account Name[:=\s]+([A-Za-z0-9_@.-]+)`)

// process decodes the incoming JSON bytes into RawMsg, extracts fields using
// regex/heuristics and calls forward to send the structured log to the
// central server.
func process(b []byte) {
	var rm RawMsg
	if err := json.NewDecoder(bytes.NewReader(b)).Decode(&rm); err != nil {
		fmt.Println("invalid json", err)
		return
	}
	parsed := Parsed{RawMessage: rm.Message}
	// map numeric severity codes to human-friendly levels used for queries
	if m := severityRe.FindStringSubmatch(rm.Message); len(m) > 1 {
		code := m[1]
		// simple mapping: 134 -> error, 86 -> warn, otherwise info
		switch code {
		case "134":
			parsed.Severity = "error"
		case "86":
			parsed.Severity = "warn"
		default:
			parsed.Severity = "info"
		}
	}
	if m := hostTimeRe.FindStringSubmatch(rm.Message); len(m) > 3 {
		parsed.Hostname = m[1]
		parsed.Timestamp = m[2]
		parsed.EventCategory = detectCategory(m[3])
		parsed.Username = extractUser(m[3])
	} else {
		parsed.Timestamp = time.Now().UTC().Format(time.RFC3339)
		parsed.EventCategory = detectCategory(rm.Message)
		parsed.Username = extractUser(rm.Message)
	}
	parsed.EventSource = detectSource(parsed.EventCategory)
	if blacklist[parsed.Username] {
		parsed.IsBlacklisted = true
	}
	// send to forwarder which will POST to log-server
	forward(parsed)
}

// detectCategory contains simple keyword heuristics to classify the event.
func detectCategory(s string) string {
	low := strings.ToLower(s)
	// windows-specific login phrasing
	if strings.Contains(low, "logged on") || strings.Contains(low, "account was successfully logged on") {
		return "windows_login"
	}
	// generic login / auth attempts
	if strings.Contains(low, "login attempt") || strings.Contains(low, "user login") || strings.Contains(low, "logged in") {
		return "linux_login"
	}
	// logout/session end
	if strings.Contains(low, "session closed") || strings.Contains(low, "session terminated") || strings.Contains(low, "session end") {
		if strings.Contains(low, "windows") {
			return "windows_logout"
		}
		return "linux_logout"
	}
	if strings.Contains(low, "sudo") {
		return "syslog"
	}
	return "event"
}

// detectSource guesses linux/windows based on category keywords.
func detectSource(cat string) string {
	if strings.HasPrefix(cat, "login") || strings.HasPrefix(cat, "logout") || strings.HasPrefix(cat, "sys") {
		return "linux"
	}
	return "windows"
}

// extractUser returns the username found in the message or "unknown".
func extractUser(s string) string {
	if m := userRe.FindStringSubmatch(s); len(m) > 1 {
		return m[1]
	}
	if m := userRe2.FindStringSubmatch(s); len(m) > 1 {
		return m[1]
	}
	fields := strings.Fields(s)
	for i, f := range fields {
		if f == "user" || f == "user=" || f == "Account" {
			if i+1 < len(fields) {
				return strings.Trim(fields[i+1], ":,")
			}
		}
	}
	return "unknown"
}
