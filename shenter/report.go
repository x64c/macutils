package main

import (
	"fmt"
	"strings"
)

// printState renders one profile's state and reports whether Shift+Enter is
// bound. It only formats: every read happens in inspect, so printing never
// re-reads preferences the caller already has.
func printState(state profileState) bool {
	if !state.exists {
		fmt.Printf("profile              : %s (NOT FOUND)\n", state.name)
		return false
	}
	value, present := state.bound[boundKey]

	fmt.Printf("profile              : %s\n", state.name)
	fmt.Printf("%s (shift+Return) : %s\n", boundKey, describe(value, present))
	if state.meta != "" {
		fmt.Printf("%-20s : %s (option+enter fallback)\n", metaPref, state.meta)
	}

	if value == shiftEnterValue {
		fmt.Println("status               : OK - Shift+Enter sends ESC CR")
		return true
	}
	fmt.Printf("status               : NOT BOUND - run `%s` to apply\n", progName)
	return false
}

// describe renders the bound value as hex bytes, since it is unprintable.
func describe(value string, present bool) string {
	if !present {
		return "(absent)"
	}
	var b strings.Builder
	for _, c := range []byte(value) {
		fmt.Fprintf(&b, "%#02x ", c)
	}
	return strings.TrimSpace(b.String())
}
