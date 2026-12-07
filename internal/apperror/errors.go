package apperror

import "errors"

var (
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrUserNotFound          = errors.New("user not found")

	ErrInvalidUsername    = errors.New("invalid username: must be 3-32 characters of letters, digits or underscore")
	ErrInvalidPassword    = errors.New("invalid password: must be 6-72 bytes")
	ErrInvalidNickname    = errors.New("invalid nickname: must be 1-32 characters")
	ErrInvalidCredentials = errors.New("invalid username or password")
)
