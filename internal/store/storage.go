package store

import (
	"fmt"

	"github.com/kabirnayeem99/randomusergo/internal/model"
)

type Storage struct {
	users []model.User
}

func NewStorage() *Storage {
	return &Storage{}
}

func (s *Storage) AddUser(u model.User) error {
	err := u.Validate()
	if err != nil {
		return fmt.Errorf("failed to validate user: %w", err)
	}
	users := append(s.users, u)
	s.users = users
	return nil
}

func (s *Storage) ListUsers() ([]model.User, error) {
	return s.users, nil
}

func (s *Storage) GetUserByID(id string) (model.User, error) {
	if len(s.users) == 0 {
		return model.User{}, ErrUserListEmpty
	}
	for _, u := range s.users {
		if u.ID == id {
			return u, nil
		}
	}
	return model.User{}, ErrUserNotFound
}

func (s *Storage) DeleteUserByID(id string) error {
	for i, u := range s.users {
		if u.ID == id {
			s.users = append(s.users[:i], s.users[i+1:]...)
			return nil
		}
	}
	return ErrUserNotFound
}
