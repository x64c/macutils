package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// backup snapshots the whole preference domain and returns the file written.
// Only called when something is about to change.
func backup() (string, error) {
	src, err := prefsPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}

	dir, err := stateDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	// Millisecond precision, plus a counter: several runs inside the same second
	// would otherwise overwrite each other's backups.
	stamp := time.Now().Format("20060102-150405.000")
	dst := filepath.Join(dir, stamp+".plist")
	for i := 1; ; i++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		}
		dst = filepath.Join(dir, fmt.Sprintf("%s-%d.plist", stamp, i))
	}
	return dst, os.WriteFile(dst, data, 0o600)
}
