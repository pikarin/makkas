package datadir_test

import (
	"os"
	"path/filepath"
	"testing"

	"app/internal/datadir"
)

func TestCreateEnvWritesTheReleaseSettingsReadableOnlyByTheOwner(t *testing.T) {
	dir := t.TempDir()

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2FtcGxlLWtleQ=="); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dir, ".env"), `APP_NAME=makkas
APP_ENV=production
APP_DEBUG=false
APP_KEY=base64:c2FtcGxlLWtleQ==
APP_URL=http://127.0.0.1:8765
SERVER_HOST=127.0.0.1
SERVER_PORT=8765
DATABASE_URL=sqlite:storage/database.sqlite
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=sync
`)
	info, err := os.Stat(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf(".env mode = %o, want 600", mode)
	}
}

func TestCreateEnvNeverOverwritesAnExistingFile(t *testing.T) {
	dir := t.TempDir()
	if err := datadir.CreateEnv(dir, "makkas", "base64:Zmlyc3Qta2V5"); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2Vjb25kLWtleQ=="); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dir, ".env"), string(first))
}
