package services

import (
	"context"
	"io"
	"log/slog"

	"github.com/google/uuid"
)

// FileStore keeps the files that users upload. The real one is storage.Local. Services
// know only this small interface, so a test can use any folder and a later version
// could keep the files in a cloud bucket instead.
type FileStore interface {
	// Save writes the file and returns its size. It fails with storage.ErrTooLarge
	// when the content is bigger than maxBytes.
	Save(ctx context.Context, tenantID, fileID uuid.UUID, content io.Reader, maxBytes int64) (int64, error)
	// Path says where a file is on disk.
	Path(tenantID, fileID uuid.UUID) string
	// Remove deletes a file. A file that is already gone is not an error.
	Remove(tenantID, fileID uuid.UUID) error
}

// removeFiles deletes files from disk after their records were deleted from the
// database. A failure is only logged: the user's action has worked, and a file that
// stays behind harms nobody, because no record points to it any more.
func removeFiles(files FileStore, tenantID uuid.UUID, ids []uuid.UUID) {
	for _, id := range ids {
		if err := files.Remove(tenantID, id); err != nil {
			slog.Warn("could not remove an uploaded file", "file_id", id, "error", err)
		}
	}
}
