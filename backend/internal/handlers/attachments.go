package handlers

import (
	"errors"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// multipartOverhead is room for the headers and borders around the file in an upload,
// on top of the largest file that is allowed.
const multipartOverhead = 1 << 20

// AttachmentHandler serves the files of tasks.
type AttachmentHandler struct{ attachments *services.AttachmentService }

// NewAttachmentHandler creates the handler.
func NewAttachmentHandler(attachments *services.AttachmentService) *AttachmentHandler {
	return &AttachmentHandler{attachments: attachments}
}

// List returns the files of a task.
//
//	@Summary	Files of a task
//	@Tags		Files
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id	path		string	true	"Task ID"
//	@Success	200	{object}	dto.AttachmentListResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/tasks/{id}/attachments [get]
func (h *AttachmentHandler) List(c *gin.Context) {
	taskID, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	list, err := h.attachments.List(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c), taskID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := dto.AttachmentListResponse{Items: make([]dto.AttachmentResponse, len(list.Items)), MaxUploadMb: list.MaxUploadMB}
	for i, view := range list.Items {
		response.Items[i] = toAttachmentResponse(view)
	}
	c.JSON(http.StatusOK, response)
}

// Upload saves a file on a task.
//
//	@Summary		Upload a file to a task
//	@Description	Send the file in the form field "file". The size limit is a platform setting.
//	@Tags			Files
//	@Security		BearerAuth
//	@Accept			mpfd
//	@Produce		json
//	@Param			id		path		string	true	"Task ID"
//	@Param			file	formData	file	true	"The file"
//	@Success		201		{object}	dto.AttachmentResponse
//	@Failure		403		{object}	dto.ErrorResponse	"No permission to upload"
//	@Failure		404		{object}	dto.ErrorResponse
//	@Failure		413		{object}	dto.ErrorResponse	"The file is too large"
//	@Failure		422		{object}	dto.ErrorResponse	"Empty, or a type that is not allowed"
//	@Router			/tasks/{id}/attachments [post]
func (h *AttachmentHandler) Upload(c *gin.Context) {
	taskID, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	limit, err := h.attachments.MaxUploadBytes(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	// Reading stops here when the upload is far over the limit, so a huge file cannot
	// fill the disk before anybody looks at it.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit+multipartOverhead)
	header, err := c.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &tooBig):
			_ = c.Error(apperror.New(http.StatusRequestEntityTooLarge, "file_too_large",
				"The file is larger than the allowed size."))
		case errors.Is(err, http.ErrMissingFile):
			_ = c.Error(apperror.Validation(map[string]string{"file": "Choose a file."}))
		default:
			_ = c.Error(apperror.BadRequest("The upload could not be read."))
		}
		return
	}
	file, err := header.Open()
	if err != nil {
		_ = c.Error(apperror.BadRequest("The upload could not be read."))
		return
	}
	defer file.Close()

	view, err := h.attachments.Upload(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), taskID,
		services.UploadInput{Name: header.Filename, Size: header.Size, Content: file})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toAttachmentResponse(view))
}

// Download sends a file.
//
//	@Summary		Download a file
//	@Description	Only people who can see the task get the file.
//	@Tags			Files
//	@Security		BearerAuth
//	@Produce		octet-stream
//	@Param			id	path	string	true	"File ID"
//	@Success		200	file	binary
//	@Failure		404	{object}	dto.ErrorResponse
//	@Router			/attachments/{id}/download [get]
func (h *AttachmentHandler) Download(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	file, err := h.attachments.Download(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	if _, err := os.Stat(file.Path); err != nil {
		_ = c.Error(apperror.NotFound("The file is not available."))
		return
	}

	// "attachment" makes the browser save the file and never open it, and "nosniff"
	// stops the browser from guessing another type. Together they keep an uploaded
	// file from ever running as a page.
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", file.ContentType)
	c.FileAttachment(file.Path, file.Name)
}

// Delete removes a file.
//
//	@Summary	Delete a file
//	@Tags		Files
//	@Security	BearerAuth
//	@Param		id	path	string	true	"File ID"
//	@Success	204
//	@Failure	403	{object}	dto.ErrorResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/attachments/{id} [delete]
func (h *AttachmentHandler) Delete(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.attachments.Delete(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id))
}

func toAttachmentResponse(view services.AttachmentView) dto.AttachmentResponse {
	record := view.Attachment
	response := dto.AttachmentResponse{
		ID: record.ID, FileName: record.FileName, ContentType: record.ContentType,
		SizeBytes: record.SizeBytes, CreatedAt: record.CreatedAt,
		Access: dto.AttachmentAccessResponse{Delete: view.Access.Delete},
	}
	if uploader := record.Edges.UploadedBy; uploader != nil {
		response.UploadedBy = toPersonResponse(uploader)
	}
	return response
}
