package server

import (
	"encoding/json"
	"net/http"

	"github.com/kabirnayeem99/randomusergo/internal/model"
)

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	u := model.User{}
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "wrong user data.")
		return
	}

	err = s.Storage.AddUser(u)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.Storage.ListUsers()

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleGetUserByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "ID is required.")
		return
	}

	u, err := s.Storage.GetUserByID(id)

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		writeJSONError(w, http.StatusBadRequest, "ID is required.")
		return
	}

	u, err := s.Storage.GetUserByID(id)

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = s.Storage.DeleteUserByID(id)

	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, u)
}
