package main

import "testing"

func TestExtractUser(t *testing.T) {
	cases := map[string]string{
		"sudo: pam_unix(sudo:session): session opened for user root(uid=0)": "root",
		"A user account was successfully logged on. Account Name: Motadata": "Motadata",
		"User login attempt: user=alice result=SUCCESS":                     "alice",
		"no user here": "unknown",
	}
	for in, want := range cases {
		got := extractUser(in)
		if got != want {
			t.Fatalf("input=%q want=%q got=%q", in, want, got)
		}
	}
}
