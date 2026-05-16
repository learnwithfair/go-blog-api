package apperror

import "errors"

var (
	ErrNotFound         = errors.New("record not found")
	ErrForbidden        = errors.New("forbidden")
	ErrInvalidCreds     = errors.New("invalid credentials")
	ErrEmailTaken       = errors.New("email already in use")
	ErrInvalidToken     = errors.New("invalid or expired token")
	ErrInternal         = errors.New("internal server error")
)
