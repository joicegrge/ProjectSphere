package handlers

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"projectsphere/backend/internal/apperror"
)

// maxBodyBytes limits JSON bodies, so nobody can fill the server's memory.
const maxBodyBytes = 1 << 20 // 1 MB

// init makes validation errors use the JSON name ("email"), not the Go name.
func init() {
	if validate, ok := binding.Validator.Engine().(*validator.Validate); ok {
		validate.RegisterTagNameFunc(func(field reflect.StructField) string {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			return name
		})
	}
}

// bindJSON reads the body into target and checks its validation rules.
func bindJSON(c *gin.Context, target any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

	err := c.ShouldBindJSON(target)
	if err == nil {
		return nil
	}

	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return apperror.BadRequest("The request is not valid JSON.")
	}
	fields := make(map[string]string, len(invalid))
	for _, problem := range invalid {
		fields[problem.Field()] = fieldMessage(problem)
	}
	return apperror.Validation(fields)
}

// fieldMessage explains a broken rule in words that a user understands.
func fieldMessage(problem validator.FieldError) string {
	switch problem.Tag() {
	case "required":
		return "This field is required."
	case "email":
		return "Enter a valid email address."
	case "max":
		return "Use at most " + problem.Param() + " characters."
	default:
		return "This value is not valid."
	}
}
