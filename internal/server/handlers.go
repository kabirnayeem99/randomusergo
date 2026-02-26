package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/kabirnayeem99/randomusergo/internal/model"
	"github.com/kabirnayeem99/randomusergo/internal/store"
	"github.com/kabirnayeem99/randomusergo/internal/validation"
)

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	u := model.User{}
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, errorCodeBadRequest, "wrong user data.")
		return
	}
	u.ID = uuid.NewString()

	err = s.Storage.AddUser(u)
	if err != nil {
		var validationErr validation.ValidationError
		switch {
		case errors.As(err, &validationErr), errors.Is(err, store.ErrUserIDEmpty):
			writeJSONError(w, http.StatusBadRequest, errorCodeValidationFailed, err.Error())
		case errors.Is(err, store.ErrUserIDExists):
			writeJSONError(w, http.StatusConflict, errorCodeConflict, err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	writeJSONSuccess(w, http.StatusCreated, u)
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users := s.Storage.ListUsers()
	writeJSONSuccess(w, http.StatusOK, users)
}

func (s *Server) handleGetUserByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, errorCodeBadRequest, "ID is required.")
		return
	}

	u, err := s.Storage.GetUserByID(id)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrUserNotFound):
			writeJSONError(w, http.StatusNotFound, errorCodeUserNotFound, err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	writeJSONSuccess(w, http.StatusOK, u)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		writeJSONError(w, http.StatusBadRequest, errorCodeBadRequest, "ID is required.")
		return
	}

	u, err := s.Storage.GetUserByID(id)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrUserNotFound):
			writeJSONError(w, http.StatusNotFound, errorCodeUserNotFound, err.Error())
		default:
			writeJSONError(w, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	err = s.Storage.DeleteUserByID(id)

	if err != nil {
		if errors.Is(err, store.ErrUserNotFound) {
			writeJSONError(w, http.StatusNotFound, errorCodeUserNotFound, err.Error())
		} else {
			writeJSONError(w, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	writeJSONSuccess(w, http.StatusOK, u)
}
