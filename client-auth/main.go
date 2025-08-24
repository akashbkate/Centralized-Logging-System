package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	cfg := DefaultClientConfig()
	if env := os.Getenv("COLLECTOR_ADDR"); env != "" {
		cfg.CollectorAddr = env
	}
	rand.Seed(time.Now().UnixNano())
	hostname, _ := os.Hostname()

	sender, err := NewSender(cfg.CollectorAddr)
	if err != nil {
		fmt.Println("failed to connect to collector:", err)
		return
	}
	defer sender.Close()

	for {
		m := GenerateLoginMsg(hostname)
		b := MarshalMsg(m)
		if err := sender.Send(b); err != nil {
			fmt.Println("send error:", err)
		}
		time.Sleep(time.Duration(cfg.MinDelayMs+rand.Intn(cfg.MaxDelayMs-cfg.MinDelayMs)) * time.Millisecond)
	}
}
