package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// This file is the only place that touches the preference domain.
//
// All plist handling is delegated to plutil, so nothing here parses a plist
// itself. That is deliberate on two counts:
//
//   - A profile holds <data> blobs (archived NSColor), so the domain as a whole
//     cannot round-trip through JSON. Only the keyMapBoundKeys subtree can,
//     because it is all strings -- and that is exactly the subtree being edited.
//   - The value being written contains a raw 0x1B, which is not legal in XML 1.0.
//     JSON can represent it as an escaped code point, so JSON is the safe
//     interchange format for that one subtree.
//
// Writes go through `defaults import` rather than editing the file in place,
// because cfprefsd caches the domain and would otherwise clobber the edit.

// prefsPath is the on-disk location of the preference domain.
func prefsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "Preferences", domain+".plist"), nil
}

// keyPath builds a plutil key path, escaping literal dots in profile names.
func keyPath(profile string, tail ...string) string {
	backslash := string([]byte{0x5c})
	escaped := strings.ReplaceAll(profile, ".", backslash+".")
	return strings.Join(append([]string{profilesDict, escaped}, tail...), ".")
}

// defaultProfile is the profile Terminal opens new windows with.
func defaultProfile() (string, error) {
	out, err := run("defaults", "read", domain, "Default Window Settings")
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(out)
	if name == "" {
		return "", errors.New("empty profile name")
	}
	return name, nil
}

// exportDomain writes the live preference domain to a temp file, which the
// caller is responsible for removing. The XML it emits can contain raw control
// bytes, so the result is only ever handed to plutil, never to a strict parser.
func exportDomain() (string, error) {
	f, err := os.CreateTemp("", "prefs-*.plist")
	if err != nil {
		return "", err
	}
	name := f.Name()
	f.Close()

	if _, err := run("defaults", "export", domain, name); err != nil {
		os.Remove(name)
		return "", err
	}
	step("exported %s to %s", domain, name)
	return name, nil
}

// importDomain writes an exported domain file back through cfprefsd.
func importDomain(path string) error {
	if _, err := run("defaults", "import", domain, path); err != nil {
		return fmt.Errorf("importing %s: %w", domain, err)
	}
	step("imported %s back into %s", path, domain)
	return nil
}

func profileExists(path, profile string) bool {
	_, err := run("plutil", "-extract", keyPath(profile), "xml1", "-o", os.DevNull, path)
	return err == nil
}

// readPref reads a single scalar preference from a profile.
func readPref(path, profile, key string) (string, error) {
	out, err := run("plutil", "-extract", keyPath(profile, key), "raw", "-o", "-", path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// readBound returns the profile's key bindings and whether the dict was already
// present, which decides between plutil's -insert and -replace on write.
func readBound(path, profile string) (map[string]string, bool, error) {
	out, err := run("plutil", "-extract", keyPath(profile, boundKeysDict), "json", "-o", "-", path)
	if err != nil {
		// Expected whenever the profile has never had a binding; the preceding
		// traced plutil failure is not a problem.
		step("no %s in profile %q yet (the plutil failure above is expected)", boundKeysDict, profile)
		return map[string]string{}, false, nil
	}

	bound := map[string]string{}
	if err := json.Unmarshal([]byte(out), &bound); err != nil {
		return nil, false, fmt.Errorf("parsing %s: %w", boundKeysDict, err)
	}
	step("read %d binding(s) from profile %q", len(bound), profile)
	return bound, true, nil
}

// writeBound stores the bindings, removing the dict entirely when it is empty
// rather than leaving an empty one behind.
func writeBound(path, profile string, bound map[string]string, existed bool) error {
	kp := keyPath(profile, boundKeysDict)

	if len(bound) == 0 {
		if !existed {
			step("nothing to write: no bindings and no existing %s", boundKeysDict)
			return nil
		}
		step("removing now-empty %s", boundKeysDict)
		_, err := run("plutil", "-remove", kp, path)
		return err
	}

	encoded, err := json.Marshal(bound)
	if err != nil {
		return err
	}
	op := "-insert"
	if existed {
		op = "-replace"
	}
	step("writing %d binding(s) with plutil %s", len(bound), op)
	_, err = run("plutil", op, kp, "-json", string(encoded), path)
	return err
}
