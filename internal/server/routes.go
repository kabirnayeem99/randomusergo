package server

func (s *Server) routes() {
	mux := s.mux
	mux.HandleFunc("POST /users", s.handleCreateUser)
	mux.HandleFunc("GET /users", s.handleListUsers)
	mux.HandleFunc("GET /users/{id}", s.handleGetUserByID)
	mux.HandleFunc("DELETE /users/{id}", s.handleDeleteUser)
}
