package handlers

import (
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"projectsphere/backend/internal/apperror"
	"projectsphere/backend/internal/domain"
	"projectsphere/backend/internal/dto"
	"projectsphere/backend/internal/middleware"
	"projectsphere/backend/internal/repositories"
	"projectsphere/backend/internal/services"
)

// maxBodyBytes limits JSON bodies, so nobody can fill the server's memory.
const maxBodyBytes = 1 << 20 // 1 MB

// init prepares the validator that checks all requests.
func init() {
	validate, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	// Errors use the name from the request ("email"), not the Go name ("Email").
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := field.Tag.Get("json")
		if name == "" {
			name = field.Tag.Get("form")
		}
		name, _, _ = strings.Cut(name, ",")
		return name
	})

	// Our own rules, used in "binding" tags.
	rules := map[string]validator.Func{
		"notblank":   func(f validator.FieldLevel) bool { return strings.TrimSpace(f.Field().String()) != "" },
		"tenantcode": func(f validator.FieldLevel) bool { return domain.TenantCode.MatchString(f.Field().String()) },
		"permission": func(f validator.FieldLevel) bool {
			return slices.Contains(domain.Permission("").Values(), f.Field().String())
		},
	}
	for name, rule := range rules {
		if err := validate.RegisterValidation(name, rule); err != nil {
			panic(err) // only possible through a mistake in this file
		}
	}
}

// bindJSON reads the body into target and checks its validation rules.
func bindJSON(c *gin.Context, target any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	return bindError(c.ShouldBindJSON(target), "The request is not valid JSON.")
}

// bindQuery does the same for the parameters after the "?" in the URL.
func bindQuery(c *gin.Context, target any) error {
	return bindError(c.ShouldBindQuery(target), "The parameters of this request are not valid.")
}

// bindError turns the result of the validator into an error for the client.
func bindError(err error, unreadable string) error {
	if err == nil {
		return nil
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return apperror.BadRequest(unreadable)
	}
	fields := make(map[string]string, len(invalid))
	for _, problem := range invalid {
		fields[problem.Field()] = fieldMessage(problem)
	}
	return apperror.Validation(fields)
}

// fieldMessage explains a broken rule in words that a user understands.
func fieldMessage(problem validator.FieldError) string {
	isNumber := problem.Kind() == reflect.Int
	switch problem.Tag() {
	case "required", "notblank":
		return "This field is required."
	case "email":
		return "Enter a valid email address."
	case "permission":
		return "This is not a known permission."
	case "url":
		return "Enter a full web address, such as https://example.com."
	case "datetime":
		return "Enter a valid date."
	case "uuid":
		return "This is not a valid ID."
	case "tenantcode":
		return "Use only lowercase letters, numbers and single hyphens."
	case "min":
		if isNumber {
			return "Enter at least " + problem.Param() + "."
		}
		return "Use at least " + problem.Param() + " characters."
	case "max":
		if isNumber {
			return "Enter at most " + problem.Param() + "."
		}
		return "Use at most " + problem.Param() + " characters."
	default:
		return "This value is not valid."
	}
}

// pathID reads the ":id" of the URL. Anything that is not an ID cannot exist.
func pathID(c *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, apperror.NotFound("This record does not exist.")
	}
	return id, nil
}

// actor returns the logged-in user for the services.
func actor(c *gin.Context) services.Actor {
	return services.Actor{Identity: middleware.CurrentIdentity(c), IPAddress: c.ClientIP()}
}

// paging translates the request into the form the repositories use.
func paging(query dto.PageQuery) repositories.Paging {
	return repositories.Paging{Page: query.Page, PageSize: query.PageSize}
}

// pageResponse converts a page of records into the JSON form.
func pageResponse[In, Out any](page services.Page[In], query dto.PageQuery, convert func(In) Out) dto.PageResponse[Out] {
	items := make([]Out, len(page.Items)) // never nil, so JSON shows [] and not null
	for i, item := range page.Items {
		items[i] = convert(item)
	}
	return dto.PageResponse[Out]{Items: items, Total: page.Total, Page: query.Page, PageSize: query.PageSize}
}
