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

func GenerateWinMsg(hostname string) Msg {
	events := []string{"Microsoft-Windows-Security-Auditing", "Application", "System"}
	users := []string{"Admin", "ServiceUser", "Guest", "motadata"}
	files := []string{"C:\\Users\\Admin\\secret.txt", "C:\\Windows\\System32\\config.sys", "D:\\Projects\\report.docx"}
	ev := events[rand.Intn(len(events))]
	user := users[rand.Intn(len(users))]
	// create either login/logout events or file events; include 'session closed' phrasing
	if rand.Intn(3) == 0 {
		// produce a windows logout message (session closed) with error severity
		msg := fmt.Sprintf("session closed for user %s", user)
		raw := fmt.Sprintf("<134> %s %s %s: %s", hostname, time.Now().UTC().Format(time.RFC3339), ev, msg)
		return Msg{Message: raw}
	}
	if rand.Intn(4) == 0 {
		msg := fmt.Sprintf("A user account failed to log on. Account Name: %s", user)
		raw := fmt.Sprintf("<134> %s %s %s: %s", hostname, time.Now().UTC().Format(time.RFC3339), ev, msg)
		return Msg{Message: raw}
	}
	actions := []string{"created", "modified", "deleted", "read"}
	action := actions[rand.Intn(len(actions))]
	file := files[rand.Intn(len(files))]
	raw := fmt.Sprintf("<134> %s %s %s: File %s. File Name: %s Account Name: %s", hostname, time.Now().UTC().Format(time.RFC3339), ev, action, file, user)
	return Msg{Message: raw}
}

func MarshalMsg(m Msg) []byte {
	b, _ := json.Marshal(m)
	return append(b, '\n')
}
