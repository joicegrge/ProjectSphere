package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/services"
)

// CommentHandler serves the comments on tasks.
type CommentHandler struct{ comments *services.CommentService }

// NewCommentHandler creates the handler.
func NewCommentHandler(comments *services.CommentService) *CommentHandler {
	return &CommentHandler{comments: comments}
}

// List returns one page of the comments of a task, oldest first.
//
//	@Summary	Comments of a task
//	@Tags		Comments
//	@Security	BearerAuth
//	@Produce	json
//	@Param		id		path		string			true	"Task ID"
//	@Param		query	query		dto.PageQuery	false	"Paging"
//	@Success	200		{object}	dto.CommentPage
//	@Failure	404		{object}	dto.ErrorResponse	"Not found, or not visible to this user"
//	@Router		/tasks/{id}/comments [get]
func (h *CommentHandler) List(c *gin.Context) {
	taskID, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var query dto.PageQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.comments.List(c.Request.Context(), middleware.CurrentIdentity(c), middleware.CurrentTenantID(c), taskID, paging(query))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query, toCommentResponse))
}

// Create writes a comment on a task.
//
//	@Summary	Write a comment
//	@Tags		Comments
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string				true	"Task ID"
//	@Param		body	body		dto.CommentRequest	true	"The comment"
//	@Success	201		{object}	dto.CommentResponse
//	@Failure	403		{object}	dto.ErrorResponse	"No permission to comment"
//	@Failure	404		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/tasks/{id}/comments [post]
func (h *CommentHandler) Create(c *gin.Context) {
	taskID, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.CommentRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	view, err := h.comments.Create(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), taskID, request.Body)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toCommentResponse(view))
}

// Update changes a comment. Only its author may do this.
//
//	@Summary	Edit a comment
//	@Tags		Comments
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string				true	"Comment ID"
//	@Param		body	body		dto.CommentRequest	true	"The new text"
//	@Success	200		{object}	dto.CommentResponse
//	@Failure	403		{object}	dto.ErrorResponse	"Not your comment"
//	@Failure	404		{object}	dto.ErrorResponse
//	@Router		/comments/{id} [put]
func (h *CommentHandler) Update(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.CommentRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	view, err := h.comments.Update(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, request.Body)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toCommentResponse(view))
}

// Delete removes a comment.
//
//	@Summary	Delete a comment
//	@Tags		Comments
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Comment ID"
//	@Success	204
//	@Failure	403	{object}	dto.ErrorResponse
//	@Failure	404	{object}	dto.ErrorResponse
//	@Router		/comments/{id} [delete]
func (h *CommentHandler) Delete(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.comments.Delete(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id))
}

func toCommentResponse(view services.CommentView) dto.CommentResponse {
	comment := view.Comment
	response := dto.CommentResponse{
		ID: comment.ID, Body: comment.Body, CreatedAt: comment.CreatedAt, Edited: view.Edited,
		Access: dto.CommentAccessResponse{Edit: view.Access.Edit, Delete: view.Access.Delete},
	}
	if author := comment.Edges.Author; author != nil {
		response.Author = toPersonResponse(author)
	}
	return response
}
