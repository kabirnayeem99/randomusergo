package store

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserIDEmpty  = errors.New("user id is empty")
	ErrUserIDExists = errors.New("user id already exists")
)
