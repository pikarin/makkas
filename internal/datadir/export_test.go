package datadir

import (
	"os"
	"syscall"
	"testing"
)

// WithoutHardLinks makes the data directory behave like a drive that cannot hard link (exFAT, FAT32).
func WithoutHardLinks(t *testing.T) {
	original := link
	link = func(oldname, newname string) error {
		return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: syscall.ENOTSUP}
	}
	t.Cleanup(func() { link = original })
}
