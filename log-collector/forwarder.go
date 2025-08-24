package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func forward(p Parsed) {
	server := os.Getenv("LOG_SERVER_ADDR")
	if server == "" {
		server = "http://log-server:9001/ingest"
	} else {
		server = strings.TrimRight(server, "/") + "/ingest"
	}
	b, _ := json.Marshal(p)
	req, _ := http.NewRequest("POST", server, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("forward error:", err)
		return
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		fmt.Println("server returned", resp.Status)
	}
}
