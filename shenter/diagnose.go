package main

import (
	"errors"
	"os"
	"strings"
	"time"
)

// lstartLayout matches the timestamp `ps -o lstart=` prints, e.g.
// "Thu Aug 20 17:10:00 2026". macOS ps has no etimes field, so this is the
// available way to learn when a process started.
const lstartLayout = "Mon Jan _2 15:04:05 2006"

// traceEnvironment reports the facts behind the most confusing failure mode:
// status reads OK, yet the key still does nothing.
//
// Terminal reads a profile's bindings only when it loads the profile, so an
// instance that started before the last preference write is holding an older
// copy no matter how correct the stored value is. Nothing this tool writes can
// reach it; only a full quit and relaunch can.
func traceEnvironment(profile string) {
	if !verbose {
		return
	}
	step("checking environment")

	path, err := prefsPath()
	if err != nil {
		step("prefs path unavailable: %v", err)
		return
	}
	step("prefs file     : %s", path)

	if info, err := os.Stat(path); err == nil {
		// Informational only. Terminal writes this file itself, so its mtime says
		// nothing about whether our binding reached the running instance.
		step("prefs modified : %s (by anyone, including Terminal itself)", info.ModTime().Format(time.DateTime))
	} else {
		step("prefs stat failed: %v", err)
	}

	applied, appliedTo := lastApplied()
	switch {
	case applied.IsZero():
		step("last applied   : never recorded by this tool")
	case appliedTo == "":
		step("last applied   : %s (by this tool, profile not recorded)", applied.Format(time.DateTime))
	default:
		step("last applied   : %s (by this tool, to %q)", applied.Format(time.DateTime), appliedTo)
	}

	pid := terminalPID()
	if pid == "" {
		step("Terminal.app   : not running, so a fresh launch will read current prefs")
		return
	}

	started, err := terminalStart(pid)
	if err != nil {
		step("Terminal.app   : running (pid %s), start time unknown: %v", pid, err)
		return
	}
	step("Terminal.app   : running (pid %s) since %s", pid, started.Format(time.DateTime))

	// Only warn when the last write touched the profile being reported on.
	// Bindings are per-profile, so a write to some other profile says nothing
	// about whether this one is stale in the running Terminal. An unrecorded
	// profile (older marker format) is treated as a match, erring toward warning.
	sameProfile := appliedTo == "" || appliedTo == profile
	if !applied.IsZero() && started.Before(applied) && sameProfile {
		step("WARNING: Terminal has been running since before this tool last wrote")
		step("         to %q, so it may still hold an older copy of that profile.", profile)
		step("         Quit it fully (Cmd+Q, not just closing windows) and relaunch.")
	}
}

// terminalStart returns when the given process started.
func terminalStart(pid string) (time.Time, error) {
	out, err := run("ps", "-o", "lstart=", "-p", pid)
	if err != nil {
		return time.Time{}, err
	}
	stamp := strings.TrimSpace(out)
	if stamp == "" {
		return time.Time{}, errors.New("empty start time")
	}
	return time.ParseInLocation(lstartLayout, stamp, time.Local)
}
