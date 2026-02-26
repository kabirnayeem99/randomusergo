package store

import "errors"

var (
	ErrUserListEmpty = errors.New("user list is empty")
	ErrUserNotFound  = errors.New("user not found")
	ErrUserIDEmpty   = errors.New("user id is empty")
	ErrUserIDExists  = errors.New("user id already exists")
)
