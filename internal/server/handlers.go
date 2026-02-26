package server

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kabirnayeem99/randomusergo/internal/model"
	"github.com/kabirnayeem99/randomusergo/internal/store"
	"github.com/kabirnayeem99/randomusergo/internal/validation"
)

func (s *Server) handleCreateUser(c *gin.Context) {
	u := model.User{}
	err := c.ShouldBindJSON(&u)
	if err != nil {
		writeJSONError(c, http.StatusBadRequest, errorCodeBadRequest, "wrong user data.")
		return
	}
	u.ID = uuid.NewString()

	err = s.Storage.AddUser(u)
	if err != nil {
		var validationErr validation.ValidationError
		switch {
		case errors.As(err, &validationErr), errors.Is(err, store.ErrUserIDEmpty):
			writeJSONError(c, http.StatusBadRequest, errorCodeValidationFailed, err.Error())
		case errors.Is(err, store.ErrUserIDExists):
			writeJSONError(c, http.StatusConflict, errorCodeConflict, err.Error())
		default:
			writeJSONError(c, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	writeJSONSuccess(c, http.StatusCreated, u)
}

func (s *Server) handleListUsers(c *gin.Context) {
	users := s.Storage.ListUsers()
	writeJSONSuccess(c, http.StatusOK, users)
}

func (s *Server) handleGetUserByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		writeJSONError(c, http.StatusBadRequest, errorCodeBadRequest, "ID is required.")
		return
	}

	u, err := s.Storage.GetUserByID(id)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrUserNotFound):
			writeJSONError(c, http.StatusNotFound, errorCodeUserNotFound, err.Error())
		default:
			writeJSONError(c, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	writeJSONSuccess(c, http.StatusOK, u)
}

func (s *Server) handleDeleteUser(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		writeJSONError(c, http.StatusBadRequest, errorCodeBadRequest, "ID is required.")
		return
	}

	u, err := s.Storage.GetUserByID(id)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrUserNotFound):
			writeJSONError(c, http.StatusNotFound, errorCodeUserNotFound, err.Error())
		default:
			writeJSONError(c, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	err = s.Storage.DeleteUserByID(id)

	if err != nil {
		if errors.Is(err, store.ErrUserNotFound) {
			writeJSONError(c, http.StatusNotFound, errorCodeUserNotFound, err.Error())
		} else {
			writeJSONError(c, http.StatusInternalServerError, errorCodeInternal, err.Error())
		}
		return
	}

	writeJSONSuccess(c, http.StatusOK, u)
}
