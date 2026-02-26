package store

import (
	"fmt"
	"strings"
	"sync"

	"github.com/kabirnayeem99/randomusergo/internal/model"
)

type Storage struct {
	mu    sync.RWMutex
	users []model.User
}

func NewStorage() *Storage {
	return &Storage{
		users: model.GenerateMockUsers(10),
	}
}

func (s *Storage) AddUser(u model.User) error {
	err := u.Validate()
	if err != nil {
		return fmt.Errorf("failed to validate user: %w", err)
	}

	id := strings.TrimSpace(u.ID)
	if id == "" {
		return ErrUserIDEmpty
	}
	u.ID = id

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.users {
		if existing.ID == id {
			return ErrUserIDExists
		}
	}

	s.users = append(s.users, u)
	return nil
}

func (s *Storage) ListUsers() ([]model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]model.User, len(s.users))
	copy(users, s.users)
	return users, nil
}

func (s *Storage) GetUserByID(id string) (model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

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
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, u := range s.users {
		if u.ID == id {
			s.users = append(s.users[:i], s.users[i+1:]...)
			return nil
		}
	}
	return ErrUserNotFound
}
