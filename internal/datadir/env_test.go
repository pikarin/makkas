package datadir_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/internal/datadir"
)

func TestCreateEnvWritesTheReleaseSettingsReadableOnlyByTheOwner(t *testing.T) {
	dir := t.TempDir()

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2FtcGxlLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU="); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dir, ".env"), `APP_NAME=makkas
APP_ENV=production
APP_DEBUG=false
APP_URL=http://127.0.0.1:8765
SERVER_HOST=127.0.0.1
SERVER_PORT=8765
DATABASE_URL=sqlite:storage/database.sqlite
SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=sync
APP_KEY=base64:c2FtcGxlLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU=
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
	if err := datadir.CreateEnv(dir, "makkas", "base64:Zmlyc3Qta2V5LWZvci10ZXN0cy1vbmx5LTMyYnl0ZXM="); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2Vjb25kLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU="); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dir, ".env"), string(first))
}

func TestCreateEnvWritesTheReleaseSettingsOnADriveWithoutHardLinks(t *testing.T) {
	datadir.WithoutHardLinks(t)
	dir := t.TempDir()

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2FtcGxlLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU="); err != nil {
		t.Fatal(err)
	}

	settings, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settings), "APP_KEY=base64:c2FtcGxlLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU=\n") {
		t.Fatalf(".env = %q, want the release settings", settings)
	}
	if _, err := os.Stat(filepath.Join(dir, ".env.tmp")); !os.IsNotExist(err) {
		t.Fatalf(".env.tmp was left behind (err = %v)", err)
	}
}

func TestCreateEnvNeverOverwritesAnExistingFileOnADriveWithoutHardLinks(t *testing.T) {
	datadir.WithoutHardLinks(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_KEY=base64:Zmlyc3Qta2V5LWZvci10ZXN0cy1vbmx5LTMyYnl0ZXM=\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2Vjb25kLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU="); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dir, ".env"), "APP_KEY=base64:Zmlyc3Qta2V5LWZvci10ZXN0cy1vbmx5LTMyYnl0ZXM=\n")
}

func TestCreateEnvRefusesAnIncompleteEnvLeftByAnInterruptedFirstStart(t *testing.T) {
	written := t.TempDir()
	if err := datadir.CreateEnv(written, "makkas", "base64:c2FtcGxlLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU="); err != nil {
		t.Fatal(err)
	}
	settings, err := os.ReadFile(filepath.Join(written, ".env"))
	if err != nil {
		t.Fatal(err)
	}

	// The last byte is the closing newline: without it the settings are still complete.
	for length := range len(settings) - 1 {
		dir := t.TempDir()
		path := filepath.Join(dir, ".env")
		short := string(settings[:length])
		if err := os.WriteFile(path, []byte(short), 0o600); err != nil {
			t.Fatal(err)
		}

		err := datadir.CreateEnv(dir, "makkas", "base64:c2Vjb25kLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU=")

		if !errors.Is(err, datadir.ErrIncompleteEnv) {
			t.Fatalf("with the first %d bytes, CreateEnv() = %v, want ErrIncompleteEnv", length, err)
		}
		if !strings.Contains(err.Error(), path) {
			t.Fatalf("error %q does not name %s", err, path)
		}
		assertFile(t, path, short)
	}
}

func TestCreateEnvRefusesAnEmptyEnvOnADriveWithoutHardLinks(t *testing.T) {
	datadir.WithoutHardLinks(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	err := datadir.CreateEnv(dir, "makkas", "base64:c2Vjb25kLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU=")

	if !errors.Is(err, datadir.ErrIncompleteEnv) {
		t.Fatalf("CreateEnv() = %v, want ErrIncompleteEnv", err)
	}
	assertFile(t, filepath.Join(dir, ".env"), "")
}

func TestCreateEnvAcceptsAnEnvEditedByHand(t *testing.T) {
	dir := t.TempDir()
	edited := `# moved the key up and added a setting
APP_KEY="base64:Zmlyc3Qta2V5LWZvci10ZXN0cy1vbmx5LTMyYnl0ZXM="
APP_NAME=makkas
LOG_LEVEL=debug
DATABASE_URL=sqlite:storage/database.sqlite`
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := datadir.CreateEnv(dir, "makkas", "base64:c2Vjb25kLWtleS1mb3ItdGVzdHMtb25seS0zMmJ5dGU="); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dir, ".env"), edited)
}
