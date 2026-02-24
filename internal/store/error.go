package store

import "errors"

var (
	ErrUserListEmpty = errors.New("user list is empty")
	ErrUserNotFound  = errors.New("user not found")
)