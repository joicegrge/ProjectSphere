package dto

import (
	"time"

	"github.com/google/uuid"
)

// CommentRequest writes or changes a comment.
type CommentRequest struct {
	Body string `json:"body" binding:"required,notblank,max=5000"`
}

// CommentAccessResponse says which actions the user may do with a comment.
type CommentAccessResponse struct {
	Edit   bool `json:"edit"`
	Delete bool `json:"delete"`
}

// CommentResponse is one comment of a task.
type CommentResponse struct {
	ID        uuid.UUID             `json:"id"`
	Body      string                `json:"body"`
	Author    PersonResponse        `json:"author"`
	CreatedAt time.Time             `json:"createdAt"`
	Edited    bool                  `json:"edited"`
	Access    CommentAccessResponse `json:"access"`
}

// CommentPage names a page of comments, because the API documentation cannot describe
// PageResponse[T] directly.
type CommentPage = PageResponse[CommentResponse]

// AttachmentAccessResponse says which actions the user may do with a file.
type AttachmentAccessResponse struct {
	Delete bool `json:"delete"`
}

// AttachmentResponse is one file of a task. The place on disk is not part of it.
type AttachmentResponse struct {
	ID          uuid.UUID                `json:"id"`
	FileName    string                   `json:"fileName"`
	ContentType string                   `json:"contentType"`
	SizeBytes   int64                    `json:"sizeBytes"`
	UploadedBy  PersonResponse           `json:"uploadedBy"`
	CreatedAt   time.Time                `json:"createdAt"`
	Access      AttachmentAccessResponse `json:"access"`
}

// AttachmentListResponse is the files of a task, and the size limit for new ones.
type AttachmentListResponse struct {
	Items       []AttachmentResponse `json:"items"`
	MaxUploadMb int                  `json:"maxUploadMb"`
}
