package main

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// run executes a command and returns its stdout, folding stderr into the error
// so that a plutil or defaults failure explains itself. Every invocation is
// traced under -verbose.
func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr

	started := time.Now()
	out, err := cmd.Output()
	took := time.Since(started)

	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			err = fmt.Errorf("%s: %w: %s", name, err, msg)
		} else {
			err = fmt.Errorf("%s: %w", name, err)
		}
		traceRun(name, args, "", took, err)
		return "", err
	}

	traceRun(name, args, string(out), took, nil)
	return string(out), nil
}

// terminalPID returns the pid of a running Terminal.app, or "" if it is not
// running.
func terminalPID() string {
	out, err := exec.Command("pgrep", "-x", "Terminal").Output()
	if err != nil {
		return ""
	}
	pids := strings.Fields(string(out))
	if len(pids) == 0 {
		return ""
	}
	return pids[0]
}

// terminalRunning reports whether Terminal.app is currently running. It matters
// because Terminal keeps profiles in memory and can write them back on quit,
// undoing a change made underneath it.
func terminalRunning() bool {
	return terminalPID() != ""
}
