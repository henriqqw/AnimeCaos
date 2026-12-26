package platform

import (
	"errors"
	"io/fs"
	"os"
)

// Replaced in the tests: the disk of the machine that runs them has hard links.
var link = os.Link

// Publish installs a complete file without replacing an existing destination.
// Temporary and final files must share the same filesystem.
func Publish(temp, destination string) error {
	err := link(temp, destination)
	if err == nil {
		return os.Remove(temp)
	}
	if errors.Is(err, fs.ErrExist) {
		return err
	}
	return publishByRename(temp, destination)
}

// publishByRename serves where hard links do not exist: Android forbids them to
// apps, and exFAT and FAT32 drives do not have them. The empty file reserves the
// name, so a destination that somebody else created is still never replaced.
func publishByRename(temp, destination string) error {
	reserved, err := os.OpenFile(destination, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err = reserved.Close(); err == nil {
		err = os.Rename(temp, destination)
	}
	if err != nil {
		_ = os.Remove(destination)
	}
	return err
}
