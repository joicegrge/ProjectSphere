// Package storage keeps uploaded files on disk.
//
// A file is stored at  <root>/<organization ID>/<file ID>.  Both parts are random IDs
// made by the server. The name that the user gave the file is never used as a path, so
// a name such as "../../secret" cannot make a file land anywhere else, and one
// organization's files are never next to another's.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// ErrTooLarge is returned when a file is bigger than the limit while it is being saved.
var ErrTooLarge = errors.New("file is too large")

// Local stores files in a folder of the server.
type Local struct{ root string }

// NewLocal creates a store in the given folder. The folder is created on first use.
func NewLocal(root string) (*Local, error) {
	if root == "" {
		return nil, errors.New("the upload folder is not set")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve the upload folder: %w", err)
	}
	return &Local{root: absolute}, nil
}

// Path returns where a file is, or would be. It takes IDs and not texts, so there is no
// way to build a path that leaves the folder.
func (l *Local) Path(tenantID, fileID uuid.UUID) string {
	return filepath.Join(l.root, tenantID.String(), fileID.String())
}

// Save writes a file and returns its size. It stops reading after maxBytes and returns
// ErrTooLarge, so a file cannot be bigger than allowed even if its announced size was
// wrong. The file is written under a temporary name and renamed at the end, so nobody
// can ever read half a file.
func (l *Local) Save(_ context.Context, tenantID, fileID uuid.UUID, content io.Reader, maxBytes int64) (size int64, err error) {
	final := l.Path(tenantID, fileID)
	if err := os.MkdirAll(filepath.Dir(final), 0o750); err != nil {
		return 0, fmt.Errorf("create the folder: %w", err)
	}

	temp, err := os.OpenFile(final+".part", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return 0, fmt.Errorf("create the file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = temp.Close()
			_ = os.Remove(final + ".part")
		}
	}()

	// One byte more than allowed is read, to tell "exactly at the limit" from "over it".
	size, err = io.Copy(temp, io.LimitReader(content, maxBytes+1))
	if err != nil {
		return 0, fmt.Errorf("write the file: %w", err)
	}
	if size > maxBytes {
		return 0, ErrTooLarge
	}
	if err = temp.Close(); err != nil {
		return 0, fmt.Errorf("close the file: %w", err)
	}
	if err = os.Rename(final+".part", final); err != nil {
		return 0, fmt.Errorf("finish the file: %w", err)
	}
	return size, nil
}

// Remove deletes a file. A file that is already gone is not an error.
func (l *Local) Remove(tenantID, fileID uuid.UUID) error {
	if err := os.Remove(l.Path(tenantID, fileID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove the file: %w", err)
	}
	return nil
}
