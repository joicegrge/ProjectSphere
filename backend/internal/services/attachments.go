package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/storage"
)

const (
	maxFileNameLength = 255
	// sniffLength is how much of a file is looked at to find out what it really is.
	sniffLength = 512
)

// allowedFiles lists the kinds of file that may be uploaded, by extension. The value is
// the kind that the content must have, found by looking at the content itself
// (http.DetectContentType), or empty when the content cannot be told reliably. A
// program renamed to "report.pdf" therefore does not get in, and neither does
// anything that can run in a browser, such as .html or .svg.
var allowedFiles = map[string]string{
	".pdf": "application/pdf", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp",
	".txt": "text/plain", ".csv": "text/plain", ".md": "text/plain", ".json": "text/plain",
	".docx": "application/zip", ".xlsx": "application/zip", ".pptx": "application/zip", ".zip": "application/zip",
	".doc": "", ".xls": "", ".ppt": "",
}

// AttachmentService holds the rules for the files of tasks.
//
//   - A file can be seen, and downloaded, by everybody who can see its task.
//   - Uploading needs the permission file.upload.
//   - The person who uploaded a file, and whoever runs the project, may delete it.
type AttachmentService struct {
	store    *repositories.Store
	authz    *Authorizer
	files    FileStore
	settings *SettingsService
}

// NewAttachmentService creates the service.
func NewAttachmentService(store *repositories.Store, authz *Authorizer, files FileStore, settings *SettingsService) *AttachmentService {
	return &AttachmentService{store: store, authz: authz, files: files, settings: settings}
}

// UploadInput is a file that arrives from a user.
type UploadInput struct {
	Name    string    // as the user's computer calls it. It is checked and never used as a path.
	Size    int64     // as announced. It is checked again while the file is saved.
	Content io.Reader // the file
}

// AttachmentAccess tells the client which actions the user may do with a file.
type AttachmentAccess struct{ Delete bool }

// AttachmentView is a file record together with what the user needs to know about it.
type AttachmentView struct {
	Attachment *ent.Attachment
	Access     AttachmentAccess
}

// AttachmentList is the files of a task, and the size limit for new ones.
type AttachmentList struct {
	Items       []AttachmentView
	MaxUploadMB int
}

// DownloadFile says what to send to somebody who downloads a file.
type DownloadFile struct {
	Path        string
	Name        string
	ContentType string
}

// MaxUploadBytes is the largest file that may be uploaded, from the platform settings.
func (s *AttachmentService) MaxUploadBytes(ctx context.Context) (int64, error) {
	settings, err := s.settings.Get(ctx)
	if err != nil {
		return 0, err
	}
	return int64(settings.MaxUploadMB) << 20, nil
}

// List returns the files of a task that the user can see.
func (s *AttachmentService) List(ctx context.Context, identity domain.Identity, tenantID, taskID uuid.UUID) (AttachmentList, error) {
	found, err := visibleTask(ctx, s.store, identity, tenantID, taskID)
	if err != nil {
		return AttachmentList{}, err
	}
	settings, err := s.settings.Get(ctx)
	if err != nil {
		return AttachmentList{}, err
	}
	records, err := s.store.Attachments.ListForTask(ctx, tenantID, taskID)
	if err != nil {
		return AttachmentList{}, fmt.Errorf("list files: %w", err)
	}

	items := make([]AttachmentView, len(records))
	for i, record := range records {
		items[i] = attachmentView(record, identity, found.Edges.Project)
	}
	return AttachmentList{Items: items, MaxUploadMB: settings.MaxUploadMB}, nil
}

// Upload saves a file on a task that the user can see.
func (s *AttachmentService) Upload(ctx context.Context, actor Actor, tenantID, taskID uuid.UUID, input UploadInput) (AttachmentView, error) {
	if err := s.authz.Require(ctx, actor.Identity, domain.PermFileUpload); err != nil {
		return AttachmentView{}, err
	}
	found, err := visibleTask(ctx, s.store, actor.Identity, tenantID, taskID)
	if err != nil {
		return AttachmentView{}, err
	}
	limit, err := s.MaxUploadBytes(ctx)
	if err != nil {
		return AttachmentView{}, err
	}

	// 1. Everything that can be checked before the file is read.
	name := cleanFileName(input.Name)
	problem := func(message string) (AttachmentView, error) {
		return AttachmentView{}, apperror.Validation(map[string]string{"file": message})
	}
	switch {
	case name == "":
		return problem("The file needs a name.")
	case len([]rune(name)) > maxFileNameLength:
		return problem("The file name is too long.")
	case input.Size == 0:
		return problem("The file is empty.")
	case input.Size > limit:
		return AttachmentView{}, tooLarge(limit)
	}
	expected, allowed := allowedFiles[strings.ToLower(path.Ext(name))]
	if !allowed {
		return problem("This type of file is not allowed. Use a document, a spreadsheet, a presentation, an image, a text file or a zip file.")
	}

	// 2. Look at the content. A file is what its first bytes say, not what its name says.
	head := make([]byte, sniffLength)
	n, err := io.ReadFull(input.Content, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return AttachmentView{}, fmt.Errorf("read the file: %w", err)
	}
	head = head[:n]
	if n == 0 {
		return problem("The file is empty.")
	}
	detected, _, _ := mime.ParseMediaType(http.DetectContentType(head))
	if expected != "" && detected != expected {
		return problem("The content of the file does not match its type.")
	}

	// 3. Save it. The size is counted while writing, because the announced one may lie.
	fileID := uuid.New()
	size, err := s.files.Save(ctx, tenantID, fileID, io.MultiReader(bytes.NewReader(head), input.Content), limit)
	if errors.Is(err, storage.ErrTooLarge) {
		return AttachmentView{}, tooLarge(limit)
	}
	if err != nil {
		return AttachmentView{}, fmt.Errorf("save the file: %w", err)
	}

	// 4. The record. If it cannot be saved, the file is removed again.
	var created *ent.Attachment
	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		var err error
		created, err = tx.Attachments.Create(ctx, tenantID, repositories.NewAttachment{
			TaskID: taskID, UploadedBy: actor.UserID, FileName: name,
			StorageKey: fileID, ContentType: detected, SizeBytes: size,
		})
		if err != nil {
			return err
		}
		return tx.Audit.Record(ctx, attachmentEntry(actor, tenantID, created.ID, "attachment.uploaded",
			map[string]any{"task": found.Title, "fileName": name, "bytes": size}))
	})
	if err != nil {
		removeFiles(s.files, tenantID, []uuid.UUID{fileID})
		return AttachmentView{}, fmt.Errorf("record the file: %w", err)
	}

	created.Edges.UploadedBy, err = s.store.Users.FindInTenant(ctx, tenantID, actor.UserID)
	if err != nil {
		return AttachmentView{}, fmt.Errorf("load the uploader: %w", err)
	}
	return attachmentView(created, actor.Identity, found.Edges.Project), nil
}

// Download finds the file to send. Only people who can see the task get it. The file is
// found through its record, so there is no way to ask for a path.
func (s *AttachmentService) Download(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (DownloadFile, error) {
	record, err := s.find(ctx, identity, tenantID, id)
	if err != nil {
		return DownloadFile{}, err
	}
	fileID, err := uuid.Parse(record.StorageKey)
	if err != nil {
		return DownloadFile{}, fmt.Errorf("storage key is not an ID: %w", err)
	}
	return DownloadFile{
		Path: s.files.Path(tenantID, fileID), Name: record.FileName, ContentType: record.ContentType,
	}, nil
}

// Delete removes a file and its record.
func (s *AttachmentService) Delete(ctx context.Context, actor Actor, tenantID, id uuid.UUID) error {
	record, err := s.find(ctx, actor.Identity, tenantID, id)
	if err != nil {
		return err
	}
	if !attachmentView(record, actor.Identity, record.Edges.Task.Edges.Project).Access.Delete {
		return apperror.Forbidden("You cannot delete this file.")
	}
	fileID, err := uuid.Parse(record.StorageKey)
	if err != nil {
		return fmt.Errorf("storage key is not an ID: %w", err)
	}

	err = s.store.InTx(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Attachments.Delete(ctx, tenantID, id); err != nil {
			return err
		}
		return tx.Audit.Record(ctx, attachmentEntry(actor, tenantID, id, "attachment.deleted",
			map[string]any{"fileName": record.FileName}))
	})
	if err != nil {
		return fmt.Errorf("delete file: %w", err)
	}
	removeFiles(s.files, tenantID, []uuid.UUID{fileID}) // after the record, so nothing points to a missing file
	return nil
}

// find loads a file record of a task that the user may see.
func (s *AttachmentService) find(ctx context.Context, identity domain.Identity, tenantID, id uuid.UUID) (*ent.Attachment, error) {
	record, err := s.store.Attachments.Find(ctx, scopeOf(identity, tenantID), id)
	if ent.IsNotFound(err) {
		return nil, apperror.NotFound("This file does not exist.")
	}
	if err != nil {
		return nil, fmt.Errorf("load file: %w", err)
	}
	return record, nil
}

func attachmentView(record *ent.Attachment, identity domain.Identity, project *ent.Project) AttachmentView {
	uploader := record.UploadedByID == identity.UserID
	return AttachmentView{
		Attachment: record,
		Access:     AttachmentAccess{Delete: uploader || canManage(identity, project)},
	}
}

func tooLarge(limit int64) error {
	return apperror.New(http.StatusRequestEntityTooLarge, "file_too_large",
		fmt.Sprintf("The file is larger than %d MB.", limit>>20))
}

// cleanFileName keeps only the name of a file: no folders, no control characters. The
// result is only shown to people and put in the download header, never used as a path.
func cleanFileName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "." || name == ".." || name == "/" {
		return ""
	}
	return name
}

// attachmentEntry prepares the history entry for an action on a file.
func attachmentEntry(actor Actor, tenantID, attachmentID uuid.UUID, action string, details map[string]any) repositories.AuditEntry {
	return repositories.AuditEntry{
		TenantID: &tenantID, ActorID: &actor.UserID, Action: action,
		EntityType: "attachment", EntityID: &attachmentID, Details: details, IPAddress: actor.IPAddress,
	}
}
