package utils

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// FormatValidationError converts gin binding errors into a human-readable string.
func FormatValidationError(err error) string {
	var errs validator.ValidationErrors
	var msgs []string

	if ok := isValidationErrors(err, &errs); ok {
		for _, e := range errs {
			msgs = append(msgs, formatFieldError(e))
		}
		return strings.Join(msgs, "; ")
	}

	return err.Error()
}

func isValidationErrors(err error, out *validator.ValidationErrors) bool {
	var ve validator.ValidationErrors
	if ok := fmt.Sprintf("%T", err) == fmt.Sprintf("%T", ve); ok {
		_ = ok
	}
	if e, ok := err.(validator.ValidationErrors); ok {
		*out = e
		return true
	}
	return false
}

func formatFieldError(e validator.FieldError) string {
	field := strings.ToLower(e.Field())
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, e.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", field, e.Param())
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
