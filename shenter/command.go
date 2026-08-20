package main

import (
	"fmt"
	"os"
)

// execute resolves the target profile and runs the requested action.
func execute(opts options) error {
	// Resolve first: the environment trace is profile-specific.
	profile, err := resolveProfile(opts.profile)
	if err != nil {
		return err
	}
	traceEnvironment(profile)

	if opts.check {
		step("action: check (read-only)")

		path, err := exportDomain()
		if err != nil {
			return fmt.Errorf("exporting %s: %w", domain, err)
		}
		defer os.Remove(path)

		state, err := inspect(path, profile)
		if err != nil {
			return err
		}
		if !printState(state) {
			return exitCode{code: 1} // already reported; exit quietly
		}
		return nil
	}

	if opts.revert {
		step("action: revert")
	} else {
		step("action: apply")
	}
	return applyBinding(opts, profile)
}

// resolveProfile returns the named profile, or the one Terminal opens new
// windows with. Resolving at run time is what lets a plain re-run pick up a
// newly selected theme without arguments.
func resolveProfile(name string) (string, error) {
	if name != "" {
		step("profile: %q (from -profile)", name)
		return name, nil
	}
	profile, err := defaultProfile()
	if err != nil {
		return "", fmt.Errorf("cannot determine the default profile, pass -profile NAME: %w", err)
	}
	step("profile: %q (current default)", profile)
	return profile, nil
}
