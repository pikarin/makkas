package datadir

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Kept inside dst, so deleting dst also forgets the hash...
const hashMarker = ".unpacked-hash"

// Unpack replaces dst with src, unless dst already holds the same content.
func Unpack(src fs.FS, dst string) error {
	hash, err := contentHash(src)
	if err != nil {
		return err
	}
	if last, err := os.ReadFile(filepath.Join(dst, hashMarker)); err == nil && string(last) == hash {
		return nil
	}

	staging := dst + ".tmp"
	if err := os.RemoveAll(staging); err != nil {
		return err
	}
	if err := os.CopyFS(staging, src); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(staging, hashMarker), []byte(hash), 0o644); err != nil {
		return err
	}

	return swap(staging, dst)
}

func swap(staging, dst string) error {
	previous := dst + ".old"
	if err := os.RemoveAll(previous); err != nil {
		return err
	}
	if err := os.Rename(dst, previous); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(staging, dst); err != nil {
		return err
	}

	return os.RemoveAll(previous)
}

func contentHash(src fs.FS) (string, error) {
	hash := sha256.New()
	err := fs.WalkDir(src, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		file, err := src.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		io.WriteString(hash, path+"\x00")
		_, err = io.Copy(hash, file)

		return err
	})

	return hex.EncodeToString(hash.Sum(nil)), err
}
