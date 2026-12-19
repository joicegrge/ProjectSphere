package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/backend/ent"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/services"
)

// UserHandler serves the user management of an Organization Admin. The organization
// always comes from the login (CurrentTenantID), and never from the request.
type UserHandler struct{ users *services.UserService }

// NewUserHandler creates the handler.
func NewUserHandler(users *services.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// List returns one page of the organization's users.
//
//	@Summary	List the users of my organization
//	@Tags		Users
//	@Security	BearerAuth
//	@Produce	json
//	@Param		query	query		dto.UserListQuery	false	"Search, filter, sorting and paging"
//	@Success	200		{object}	dto.UserPage
//	@Failure	403		{object}	dto.ErrorResponse	"Only for the Organization Admin"
//	@Router		/users [get]
func (h *UserHandler) List(c *gin.Context) {
	var query dto.UserListQuery
	if err := bindQuery(c, &query); err != nil {
		_ = c.Error(err)
		return
	}
	page, err := h.users.List(c.Request.Context(), repositories.UserFilter{
		Paging:     paging(query.PageQuery),
		TenantID:   middleware.CurrentTenantID(c),
		Search:     query.Search,
		Role:       domain.Role(query.Role),
		Status:     domain.AccountStatus(query.Status),
		SortBy:     query.Sort,
		Descending: query.Direction == "desc",
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, pageResponse(page, query.PageQuery, toAdminUserResponse))
}

// Create adds a user to the organization.
//
//	@Summary	Add a user
//	@Tags		Users
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		dto.CreateUserRequest	true	"The new user"
//	@Success	201		{object}	dto.AdminUserResponse
//	@Failure	403		{object}	dto.ErrorResponse
//	@Failure	409		{object}	dto.ErrorResponse	"Email already used"
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var request dto.CreateUserRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	created, err := h.users.Create(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), services.UserInput{
		FullName: request.FullName, Email: request.Email, Role: domain.Role(request.Role),
		JobTitle: request.JobTitle, Phone: request.Phone, Password: request.Password,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toAdminUserResponse(created))
}

// Update changes the details and the role of a user.
//
//	@Summary	Edit a user
//	@Tags		Users
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string					true	"User ID"
//	@Param		body	body		dto.UpdateUserRequest	true	"New details"
//	@Success	200		{object}	dto.AdminUserResponse
//	@Failure	404		{object}	dto.ErrorResponse	"Also for users of other organizations"
//	@Failure	409		{object}	dto.ErrorResponse
//	@Failure	422		{object}	dto.ErrorResponse
//	@Router		/users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.UpdateUserRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	updated, err := h.users.Update(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, services.UserInput{
		FullName: request.FullName, Email: request.Email, Role: domain.Role(request.Role),
		JobTitle: request.JobTitle, Phone: request.Phone,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toAdminUserResponse(updated))
}

// SetStatus activates or deactivates a user.
//
//	@Summary	Activate or deactivate a user
//	@Tags		Users
//	@Security	BearerAuth
//	@Accept		json
//	@Produce	json
//	@Param		id		path		string				true	"User ID"
//	@Param		body	body		dto.StatusRequest	true	"New status"
//	@Success	200		{object}	dto.AdminUserResponse
//	@Failure	404		{object}	dto.ErrorResponse
//	@Failure	409		{object}	dto.ErrorResponse	"An administrator cannot deactivate themselves"
//	@Router		/users/{id}/status [patch]
func (h *UserHandler) SetStatus(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.StatusRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	updated, err := h.users.SetStatus(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, request.Status)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toAdminUserResponse(updated))
}

// ResetPassword sets a new temporary password.
//
//	@Summary	Reset the password of a user
//	@Tags		Users
//	@Security	BearerAuth
//	@Accept		json
//	@Param		id		path	string						true	"User ID"
//	@Param		body	body	dto.ResetPasswordRequest	true	"The new temporary password"
//	@Success	204
//	@Failure	404	{object}	dto.ErrorResponse
//	@Failure	422	{object}	dto.ErrorResponse
//	@Router		/users/{id}/password [post]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, err := pathID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}
	var request dto.ResetPasswordRequest
	if err := bindJSON(c, &request); err != nil {
		_ = c.Error(err)
		return
	}
	finish(c, h.users.ResetPassword(c.Request.Context(), actor(c), middleware.CurrentTenantID(c), id, request.Password))
}

// toAdminUserResponse copies only the fields an administrator may see.
func toAdminUserResponse(user *ent.User) dto.AdminUserResponse {
	return dto.AdminUserResponse{
		ID: user.ID, FullName: user.FullName, Email: user.Email, Role: user.Role,
		Status: user.Status, JobTitle: user.JobTitle, Phone: user.Phone,
		LastLoginAt: user.LastLoginAt, CreatedAt: user.CreatedAt,
	}
}
