package main

import (
	"os"
	"strings"
	"time"
)

// waitUntil polls cond every 200ms until it returns true or the timeout elapses.
func waitUntil(timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return cond()
}

func contains(haystack, needle string) bool { return strings.Contains(haystack, needle) }

func bytesTrimSpace(b []byte) []byte { return []byte(strings.TrimSpace(string(b))) }

func mkTempDir(prefix string) string {
	d, err := os.MkdirTemp("", "krato-"+prefix+"-")
	if err != nil {
		return os.TempDir()
	}
	return d
}
