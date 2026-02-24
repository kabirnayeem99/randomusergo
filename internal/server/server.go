package server

import (
	"net/http"

	"github.com/kabirnayeem99/randomusergo/internal/store"
)

type Server struct {
	Storage *store.Storage
	Addr    string
	mux     *http.ServeMux
}

func NewServer() *Server {
	return &Server{
		Addr:    ":9283",
		Storage: store.NewStorage(),
		mux:     http.NewServeMux(),
	}
}
