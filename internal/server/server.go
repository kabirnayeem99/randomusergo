package server

import (
	"context"
	"net/http"

	"github.com/kabirnayeem99/randomusergo/internal/store"
)

type Server struct {
	Storage *store.Storage
	Addr    string
	mux     *http.ServeMux
	httpSrv *http.Server
}

func NewServer(addr string) *Server {
	str := store.NewStorage()
	mux := http.NewServeMux()
	s := &Server{
		Addr:    addr,
		Storage: str,
		mux:     mux,
	}

	s.routes()

	s.httpSrv = &http.Server{
		Addr:    s.Addr,
		Handler: s.mux,
	}

	return s
}

func (s *Server) Start() error {
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpSrv.Shutdown(ctx)
}
