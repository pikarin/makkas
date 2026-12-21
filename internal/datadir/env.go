package datadir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"go.laravel.com/crypt"
)

// Swapped in tests: a drive without hard links cannot be created portably.
var link = os.Link

// ErrIncompleteEnv reports a .env that cannot be read or has no usable APP_KEY.
var ErrIncompleteEnv = errors.New("incomplete")

// CreateEnv writes the release settings to dir/.env, unless one is already there, and refuses an
// incomplete one.
func CreateEnv(dir, appName, appKey string) error {
	path := filepath.Join(dir, ".env")
	settings := strings.Join([]string{
		"APP_NAME=" + appName,
		"APP_ENV=production",
		"APP_DEBUG=false",
		"APP_URL=http://127.0.0.1:8765",
		"SERVER_HOST=127.0.0.1",
		"SERVER_PORT=8765",
		"DATABASE_URL=sqlite:storage/database.sqlite",
		"SESSION_DRIVER=database",
		"CACHE_STORE=database",
		"QUEUE_CONNECTION=sync",
		// Last, so any cut in the file removes or breaks the key...
		"APP_KEY=" + appKey,
		"",
	}, "\n")

	// Linking a finished file into place never leaves a half-written .env, and never replaces one...
	draft := path + ".tmp"
	if err := os.WriteFile(draft, []byte(settings), 0o600); err != nil {
		return err
	}
	defer os.Remove(draft)

	if err := link(draft, path); err != nil && !errors.Is(err, fs.ErrExist) {
		if err := createWithoutLink(path, settings); err != nil {
			return err
		}
	}

	return checkEnv(path)
}

// For drives that cannot hard link (exFAT, FAT32): a crash mid-write can leave a short .env, which checkEnv refuses...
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

// Never repairs the file: the user may have edited it, or another start may still be writing it...
func checkEnv(path string) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	settings, err := godotenv.Unmarshal(string(contents))
	if err != nil {
		return incompleteEnv(path, err.Error())
	}
	if _, err := crypt.New(settings["APP_KEY"], crypt.AES256CBC); err != nil {
		return incompleteEnv(path, "no usable APP_KEY")
	}

	return nil
}

func incompleteEnv(path, problem string) error {
	return fmt.Errorf("%s is %w (%s), probably because the first start was interrupted or another start "+
		"of makkas is still writing it: delete the file and start again to generate a new one", path, ErrIncompleteEnv, problem)
}
