package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// appliedMarker records when this tool last wrote to the preference domain.
const appliedMarker = "last-applied"

// stateDir holds backups and the last-applied marker.
func stateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", progName), nil
}

// markApplied notes that this tool just wrote to one profile.
//
// Terminal writes the same plist itself -- window state on launch and on quit --
// so the file's modification time cannot distinguish our writes from its own.
// Recording ours is what makes the staleness warning trustworthy instead of
// firing every time Terminal saves its window positions.
//
// The profile is recorded alongside the time because bindings are per-profile:
// writing to one profile says nothing about whether a running Terminal is stale
// with respect to a different one. Best effort: failing to record it costs a
// diagnostic, not correctness.
func markApplied(profile string) {
	dir, err := stateDir()
	if err != nil {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	record := fmt.Sprintf("%d\t%s\n", time.Now().Unix(), profile)
	if err := os.WriteFile(filepath.Join(dir, appliedMarker), []byte(record), 0o600); err != nil {
		step("could not record the last-applied marker: %v", err)
	}
}

// lastApplied returns when this tool last wrote and which profile it wrote to.
// The time is zero if it never has, or the marker is unreadable; the profile is
// empty for a marker written before profiles were recorded.
func lastApplied() (time.Time, string) {
	dir, err := stateDir()
	if err != nil {
		return time.Time{}, ""
	}
	data, err := os.ReadFile(filepath.Join(dir, appliedMarker))
	if err != nil {
		return time.Time{}, ""
	}

	stamp, profile, _ := strings.Cut(strings.TrimSpace(string(data)), "\t")
	secs, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return time.Time{}, ""
	}
	return time.Unix(secs, 0), profile
}
