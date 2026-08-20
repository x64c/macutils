package main

import (
	"fmt"
	"os"
)

// applyBinding adds or removes the Shift+Enter binding for one profile.
func applyBinding(opts options, profile string) error {
	path, err := exportDomain()
	if err != nil {
		return fmt.Errorf("exporting %s: %w", domain, err)
	}
	defer os.Remove(path)

	state, err := inspect(path, profile)
	if err != nil {
		return err
	}
	if !state.exists {
		return fmt.Errorf("profile %q is not present in preferences; "+
			"open Terminal > Settings > Profiles and select it once, then retry", profile)
	}
	step("profile %q found in %s", profile, profilesDict)

	// Inspect before touching anything. If the profile already holds the desired
	// state there is nothing to do: no backup, no write, no import. That keeps
	// re-running free of side effects, and lets a no-op run succeed even with
	// Terminal.app open, since nothing can be clobbered when nothing is written.
	if state.settled(opts.revert) {
		step("desired state already stored, skipping backup, write and import")
		printState(state)
		fmt.Println("\nAlready in the desired state, nothing written.")
		return nil
	}
	step("change needed, proceeding to write")

	if terminalRunning() && !opts.force {
		return exitCode{code: 1, msg: "error: Terminal.app is running.\n\n" +
			"It holds profiles in memory and can write them back on quit, silently\n" +
			"undoing this change. Quit Terminal.app (Cmd+Q) and re-run.\n\n" +
			"Use -force to proceed anyway, then quit and relaunch Terminal."}
	}
	if opts.force && terminalRunning() {
		step("Terminal.app is running but -force was given")
	}

	saved, err := backup()
	if err != nil {
		return fmt.Errorf("backing up preferences: %w", err)
	}
	fmt.Println("backup:", saved)

	if opts.revert {
		delete(state.bound, boundKey)
		step("removed %s from the in-memory binding set", boundKey)
	} else {
		state.bound[boundKey] = shiftEnterValue
		step("set %s to % x", boundKey, shiftEnterValue)
	}
	if err := writeBound(path, profile, state.bound, state.hasDict); err != nil {
		return fmt.Errorf("updating %s: %w", boundKeysDict, err)
	}
	if err := importDomain(path); err != nil {
		return err
	}
	markApplied(profile)

	return verify(opts, profile)
}

// verify confirms the change actually landed, rather than trusting that the
// write did what it claimed.
//
// This deliberately takes its own export: verifying against the snapshot read
// before the import would confirm nothing.
func verify(opts options, profile string) error {
	step("verifying against a fresh export")
	fmt.Println()

	path, err := exportDomain()
	if err != nil {
		return fmt.Errorf("exporting %s: %w", domain, err)
	}
	defer os.Remove(path)

	state, err := inspect(path, profile)
	if err != nil {
		return err
	}
	ok := printState(state)

	if opts.revert {
		if ok {
			return exitCode{code: 1, msg: "error: binding is still present after revert"}
		}
		fmt.Println("\nReverted. Relaunch Terminal.app for it to take effect.")
		return nil
	}
	if !ok {
		return exitCode{code: 1, msg: "error: binding did not take"}
	}
	fmt.Println("\nRelaunch Terminal.app, then test with `cat -v`: Shift+Enter should print ^[")
	return nil
}
