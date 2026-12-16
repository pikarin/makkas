package datadir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CreateEnv writes the release settings to dir/.env, unless one is already there.
func CreateEnv(dir, appName, appKey string) error {
	path := filepath.Join(dir, ".env")
	settings := strings.Join([]string{
		"APP_NAME=" + appName,
		"APP_ENV=production",
		"APP_DEBUG=false",
		"APP_KEY=" + appKey,
		"APP_URL=http://127.0.0.1:8765",
		"SERVER_HOST=127.0.0.1",
		"SERVER_PORT=8765",
		"DATABASE_URL=sqlite:storage/database.sqlite",
		"SESSION_DRIVER=database",
		"CACHE_STORE=database",
		"QUEUE_CONNECTION=sync",
		"",
	}, "\n")

	// Linking a finished file into place never leaves a half-written .env, and never replaces one...
	draft := path + ".tmp"
	if err := os.WriteFile(draft, []byte(settings), 0o600); err != nil {
		return err
	}
	defer os.Remove(draft)

	if err := os.Link(draft, path); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}

	return nil
}
