package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// verbose enables step-by-step tracing on stderr.
//
// It is package-level rather than carried in options because tracing reaches
// down into the exec layer, which has no reason to know about the command line.
// Everything it prints goes to stderr, so stdout stays clean for the report.
var verbose bool

// step traces one stage of the run.
func step(format string, args ...any) {
	if !verbose {
		return
	}
	fmt.Fprintf(os.Stderr, "  . "+format+"\n", args...)
}

// traceRun traces one external command, its outcome, and how long it took.
// Commands are printed in a form that can be pasted into a shell.
func traceRun(name string, args []string, out string, took time.Duration, err error) {
	if !verbose {
		return
	}
	fmt.Fprintf(os.Stderr, "  $ %s\n", shellJoin(append([]string{name}, args...)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "      failed in %s: %v\n", took.Round(time.Millisecond), err)
		return
	}
	fmt.Fprintf(os.Stderr, "      ok in %s%s\n", took.Round(time.Millisecond), preview(out))
}

// preview renders command output for a trace line. Output can contain the raw
// control bytes this tool exists to write, so it is always quoted rather than
// echoed -- printing a bare ESC to a terminal is how traces corrupt themselves.
func preview(out string) string {
	out = strings.TrimSpace(out)
	if out == "" {
		return ""
	}
	const max = 100
	truncated := ""
	if len(out) > max {
		out, truncated = out[:max], "..."
	}
	return " -> " + strconv.Quote(out) + truncated
}

// shellJoin quotes arguments that need it, so a traced command is copy-pastable.
func shellJoin(parts []string) string {
	quoted := make([]string, len(parts))
	for i, part := range parts {
		if part == "" || strings.ContainsAny(part, " \t\"'$") {
			quoted[i] = strconv.Quote(part)
			continue
		}
		quoted[i] = part
	}
	return strings.Join(quoted, " ")
}
