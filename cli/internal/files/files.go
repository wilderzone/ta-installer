// Package files has the file operations that the CLI and the installation utilities share.
package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// cancellable wraps a reader so that a long read stops promptly once ctx is
// cancelled, rather than running to completion first. Hashing a multi-gigabyte
// asset is a single io.Copy, which reads in 32KB chunks, so the check happens
// often enough to be responsive and is far too cheap to measure.
type cancellable struct {
	ctx    context.Context
	reader io.Reader
}

func (c cancellable) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.reader.Read(p)
}

// Checksum streams r through SHA256 and returns the hex-encoded digest, without
// buffering the whole input in memory.
func Checksum(r io.Reader) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// ChecksumFile returns the checksum of the file at path. It abandons the file
// part-way through if ctx is cancelled, returning context.Canceled.
func ChecksumFile(ctx context.Context, path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	return Checksum(cancellable{ctx: ctx, reader: file})
}

// Copy copies the file at source over the one at destination, creating it if it isn't there.
// The two can be on different volumes.
func Copy(source string, destination string, mode os.FileMode) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(destination, os.O_WRONLY | os.O_CREATE | os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	// Close the out file, regardless of copy errors.
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}

// RemoveOldFiles removes all ".tai-old" files from the provided directory.
func RemoveOldFiles(directory string, ignoreErrors bool) error {
	return filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if ignoreErrors {
				return nil
			}
			return err
		}

		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".tai-old") {
			return nil
		}

		err = os.Remove(path)
		if err != nil {
			if ignoreErrors {
				return nil
			}
			return err
		}

		return nil
	})
}

// RenameAndReplace replaces the file at destination with the file at source, using the
// rename-and-replace method. On Windows, this allows running executables to be replaced.
func RenameAndReplace(source string, destination string, mode os.FileMode) error {
	err := os.MkdirAll(filepath.Dir(destination), os.FileMode(0755))
	if err != nil {
		return err
	}

	// Copy the new file to the destination directory.
	temp := destination + ".tai-new"
	err = Copy(source, temp, mode)
	if err != nil {
		_ = os.Remove(temp)
		return err
	}

	// Attempt a direct replacement (to shortcut the extra steps below).
	err = os.Rename(temp, destination)
	if err == nil {
		return nil
	}

	// Rename the original file.
	old := destination + ".tai-old"
	err = os.Rename(destination, old)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		_ = os.Remove(temp)
		return err
	}

	// Move the new file into place.
	// If this operation fails, move the original file back into place.
	err = os.Rename(temp, destination)
	if err != nil {
		_ = os.Rename(old, destination)
		_ = os.Remove(temp)
		return err
	}

	// Attempt to remove the original file and/or the temp file.
	// This isn't critical, so ignore any errors.
	_ = os.Remove(old)
	_ = os.Remove(temp)

	return nil
}

// Replace does the same as Copy, but in a single step: the copy is written beside the
// destination first, and then moved over it. A copy that fails part-way never leaves a broken
// file in its place, and on Linux, an executable can be replaced while it's running.
func Replace(source string, destination string, mode os.FileMode) error {
	err := os.MkdirAll(filepath.Dir(destination), os.FileMode(0755))
	if err != nil {
		return err
	}
	return replace(destination, func(temporary string) error {
		return Copy(source, temporary, mode)
	})
}

// WriteJSON replaces the file at destination with the JSON encoding of the value, in a single step like Replace.
func WriteJSON(destination string, value any) error {
	contents, err := json.MarshalIndent(value, "", "\t")
	if err != nil {
		return err
	}
	return replace(destination, func(temporary string) error {
		return os.WriteFile(temporary, append(contents, '\n'), os.FileMode(0666))
	})
}

// replace has a new version of the file at destination written beside it, then moves it into place.
func replace(destination string, write func(temporary string) error) error {
	temporary := destination + ".tai-new"
	err := write(temporary)
	if err == nil {
		err = os.Rename(temporary, destination)
	}
	if err != nil {
		_ = os.Remove(temporary)
	}
	return err
}
