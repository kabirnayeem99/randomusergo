package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kabirnayeem99/randomusergo/internal/store"
)

type Server struct {
	Storage *store.Storage
	Addr    string
	router  *gin.Engine
	httpSrv *http.Server
}

func NewServer(addr string) *Server {
	str := store.NewStorage()
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	s := &Server{
		Addr:    addr,
		Storage: str,
		router:  router,
	}

	s.routes()

	s.httpSrv = &http.Server{
		Addr:    s.Addr,
		Handler: s.router,
	}

	return s
}

func (s *Server) Start() error {
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpSrv.Shutdown(ctx)
}
