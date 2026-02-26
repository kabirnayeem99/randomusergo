package server

func (s *Server) routes() {
	router := s.router
	router.POST("/users", s.handleCreateUser)
	router.GET("/users", s.handleListUsers)
	router.GET("/users/:id", s.handleGetUserByID)
	router.DELETE("/users/:id", s.handleDeleteUser)
}
