// Package datadir prepares the data directory a release binary runs from.
package datadir

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Locate returns MAKKAS_DATA_DIR, or data/ beside the release binary.
func Locate() (string, error) {
	if dir := os.Getenv("MAKKAS_DATA_DIR"); dir != "" {
		return filepath.Abs(dir)
	}

	binary, err := os.Executable()
	if err != nil {
		return "", err
	}
	if binary, err = filepath.EvalSymlinks(binary); err != nil {
		return "", err
	}

	return filepath.Join(filepath.Dir(binary), "data"), nil
}

// Prepare creates what the application needs in dir before it starts.
func Prepare(dir string, public fs.FS, appName, appKey string) error {
	// The SQLite driver creates the database file but not its folder...
	for _, folder := range []string{"app/private", "app/public", "framework/sessions", "logs"} {
		if err := os.MkdirAll(filepath.Join(dir, "storage", folder), 0o700); err != nil {
			return err
		}
	}
	if err := Unpack(public, filepath.Join(dir, "public")); err != nil {
		return fmt.Errorf("unpack public files: %w", err)
	}

	return CreateEnv(dir, appName, appKey)
}
