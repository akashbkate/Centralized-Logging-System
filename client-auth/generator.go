package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

type Msg struct {
	Message string `json:"message"`
}

func GenerateLoginMsg(hostname string) Msg {
	users := []string{"alice", "bob", "baduser", "motadata"}
	// occasionally generate 'root' to trigger blacklist filter
	user := users[rand.Intn(len(users))]
	if rand.Intn(10) == 0 {
		user = "root"
	}
	// use severity code 86 for warnings and occasional info
	severity := 86
	if rand.Intn(20) == 0 {
		severity = 100
	}
	ts := time.Now().UTC().Format(time.RFC3339)
	// produce login attempt phrasing so parser maps to linux_login
	raw := fmt.Sprintf("<%d> %s %s User login attempt: user=%s result=%s", severity, hostname, ts, user, mapResult())
	return Msg{Message: raw}
}

func MarshalMsg(m Msg) []byte {
	b, _ := json.Marshal(m)
	return append(b, '\n')
}

func randomSessionAction() string {
	if rand.Intn(6) == 0 {
		return "closed"
	}
	return "opened"
}

func mapResult() string {
	if rand.Intn(5) == 0 {
		return "FAIL"
	}
	return "SUCCESS"
}
