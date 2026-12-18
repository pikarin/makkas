package datadir_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"app/internal/datadir"
)

func TestUnpackWritesEveryEmbeddedFileOnFirstRun(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "public")
	src := fstest.MapFS{
		"favicon.ico":               {Data: []byte("icon")},
		"build/.vite/manifest.json": {Data: []byte(`{"a":1}`)},
		"build/assets/app-111.js":   {Data: []byte("console.log(1)")},
	}

	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dst, "favicon.ico"), "icon")
	assertFile(t, filepath.Join(dst, "build", ".vite", "manifest.json"), `{"a":1}`)
	assertFile(t, filepath.Join(dst, "build", "assets", "app-111.js"), "console.log(1)")
}

func TestUnpackLeavesTheFolderAloneWhenTheContentIsUnchanged(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "public")
	src := fstest.MapFS{"build/assets/app-111.js": {Data: []byte("one")}}
	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}
	touched := filepath.Join(dst, "build", "assets", "app-111.js")
	if err := os.WriteFile(touched, []byte("edited on disk"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}

	assertFile(t, touched, "edited on disk")
}

func TestUnpackReplacesFilesFromAnOlderReleaseWhenTheContentChanges(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "public")
	older := fstest.MapFS{
		"build/.vite/manifest.json": {Data: []byte("old manifest")},
		"build/assets/app-111.js":   {Data: []byte("one")},
	}
	newer := fstest.MapFS{
		"build/.vite/manifest.json": {Data: []byte("new manifest")},
		"build/assets/app-222.js":   {Data: []byte("two")},
	}
	if err := datadir.Unpack(older, dst); err != nil {
		t.Fatal(err)
	}

	if err := datadir.Unpack(newer, dst); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dst, "build", ".vite", "manifest.json"), "new manifest")
	assertFile(t, filepath.Join(dst, "build", "assets", "app-222.js"), "two")
	if _, err := os.Stat(filepath.Join(dst, "build", "assets", "app-111.js")); !os.IsNotExist(err) {
		t.Fatalf("app-111.js from the older release is still there (err = %v)", err)
	}
}

func TestUnpackRestoresUnpackedFilesAndFoldersThatWereDeleted(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "public")
	src := fstest.MapFS{
		"favicon.ico":               {Data: []byte("icon")},
		"build/.vite/manifest.json": {Data: []byte(`{"a":1}`)},
		"build/assets/app-111.js":   {Data: []byte("console.log(1)")},
	}
	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dst, "favicon.ico")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dst, "build")); err != nil {
		t.Fatal(err)
	}

	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dst, "favicon.ico"), "icon")
	assertFile(t, filepath.Join(dst, "build", ".vite", "manifest.json"), `{"a":1}`)
	assertFile(t, filepath.Join(dst, "build", "assets", "app-111.js"), "console.log(1)")
}

func TestUnpackRestoresAFolderThatWasReplacedByAFile(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "public")
	src := fstest.MapFS{"build/assets/app-111.js": {Data: []byte("one")}}
	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dst, "build")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "build"), []byte("not a folder"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := datadir.Unpack(src, dst); err != nil {
		t.Fatal(err)
	}

	assertFile(t, filepath.Join(dst, "build", "assets", "app-111.js"), "one")
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", path, got, want)
	}
}
