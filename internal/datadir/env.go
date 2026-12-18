package datadir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Swapped in tests: a drive without hard links cannot be created portably.
var link = os.Link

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

	err := link(draft, path)
	if err == nil || errors.Is(err, fs.ErrExist) {
		return nil
	}

	return createWithoutLink(path, settings)
}

// Used when linking fails, as it does on drives that cannot hard link (exFAT, FAT32). Still never
// replaces a .env, but a crash mid-write can leave a short one behind.
func createWithoutLink(path, settings string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}

	_, err = file.WriteString(settings)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
	}

	return err
}
