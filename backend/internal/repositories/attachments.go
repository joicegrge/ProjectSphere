package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/attachment"
	"projectsphere/backend/ent/predicate"
	"projectsphere/backend/ent/task"
)

// attachmentListLimit is the most files that one task shows.
const attachmentListLimit = 100

// AttachmentRepository reads and writes the records of uploaded files. The files
// themselves are on disk (package storage). Like comments, an attachment can be seen
// when its task can be seen.
type AttachmentRepository struct{ client *ent.Client }

// NewAttachment is the record of a file that was saved on disk.
type NewAttachment struct {
	TaskID      uuid.UUID
	UploadedBy  uuid.UUID
	FileName    string // the name to show. It is never used as a path.
	StorageKey  uuid.UUID
	ContentType string
	SizeBytes   int64
}

// ListForTask returns the files of a task, newest first.
func (r *AttachmentRepository) ListForTask(ctx context.Context, tenantID, taskID uuid.UUID) ([]*ent.Attachment, error) {
	return r.client.Attachment.Query().
		Where(attachment.TenantID(tenantID), attachment.TaskID(taskID)).
		Order(ent.Desc(attachment.FieldCreatedAt), ent.Asc(attachment.FieldID)).
		Limit(attachmentListLimit).
		WithUploadedBy().
		All(ctx)
}

// Find loads one file record, with its task, if the scope allows the task.
func (r *AttachmentRepository) Find(ctx context.Context, scope ProjectScope, id uuid.UUID) (*ent.Attachment, error) {
	return r.client.Attachment.Query().
		Where(
			attachment.ID(id), attachment.TenantID(scope.TenantID),
			attachment.HasTaskWith(task.HasProjectWith(scope.predicate())),
		).
		WithUploadedBy().
		WithTask(func(q *ent.TaskQuery) { q.WithProject() }).
		Only(ctx)
}

// Create saves the record of a file.
func (r *AttachmentRepository) Create(ctx context.Context, tenantID uuid.UUID, data NewAttachment) (*ent.Attachment, error) {
	return r.client.Attachment.Create().
		SetTenantID(tenantID).
		SetTaskID(data.TaskID).
		SetUploadedByID(data.UploadedBy).
		SetFileName(data.FileName).
		SetStorageKey(data.StorageKey.String()).
		SetContentType(data.ContentType).
		SetSizeBytes(data.SizeBytes).
		Save(ctx)
}

// Delete removes the record and reports whether it was found.
func (r *AttachmentRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) (bool, error) {
	count, err := r.client.Attachment.Delete().
		Where(attachment.ID(id), attachment.TenantID(tenantID)).
		Exec(ctx)
	return count > 0, err
}

// FilesOfTask lists the names on disk of the files of a task. It is read before a task
// is deleted, because the database removes the records and the files would stay.
func (r *AttachmentRepository) FilesOfTask(ctx context.Context, tenantID, taskID uuid.UUID) ([]uuid.UUID, error) {
	return r.fileIDs(ctx, attachment.TenantID(tenantID), attachment.TaskID(taskID))
}

// FilesOfProject lists the names on disk of the files of all tasks of a project.
func (r *AttachmentRepository) FilesOfProject(ctx context.Context, tenantID, projectID uuid.UUID) ([]uuid.UUID, error) {
	return r.fileIDs(ctx, attachment.TenantID(tenantID), attachment.HasTaskWith(task.ProjectID(projectID)))
}

func (r *AttachmentRepository) fileIDs(ctx context.Context, where ...predicate.Attachment) ([]uuid.UUID, error) {
	keys, err := r.client.Attachment.Query().Where(where...).Select(attachment.FieldStorageKey).Strings(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(keys))
	for _, key := range keys {
		id, err := uuid.Parse(key)
		if err != nil {
			return nil, fmt.Errorf("storage key %q is not an ID: %w", key, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
