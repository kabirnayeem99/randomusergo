package model

import (
	"strings"

	"github.com/kabirnayeem99/randomusergo/internal/validation"
)

type User struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Address string `json:"address"`
}

func (u User) Validate() error {
	name := strings.TrimSpace(u.Name)
	email := strings.TrimSpace(u.Email)
	addr := strings.TrimSpace(u.Address)

	if name == "" {
		return validation.ValidationError{Field: "name", Msg: "cannot be empty"}
	}
	if !validation.IsValidName(name) {
		return validation.ValidationError{Field: "name", Msg: "invalid"}
	}

	if email == "" {
		return validation.ValidationError{Field: "email", Msg: "cannot be empty"}
	}
	if !validation.IsValidEmail(email) {
		return validation.ValidationError{Field: "email", Msg: "invalid"}
	}

	if addr == "" {
		return validation.ValidationError{Field: "address", Msg: "cannot be empty"}
	}
	if !validation.IsValidAddress(addr) {
		return validation.ValidationError{Field: "address", Msg: "invalid"}
	}

	return nil
}
