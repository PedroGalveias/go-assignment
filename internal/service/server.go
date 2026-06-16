package service

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"course-service/internal/db"
)

// Server holds the HTTP layer's dependencies and its router.
type Server struct {
	tx     *db.TxManager
	router chi.Router
}

// NewServer builds the server, wires router, and registers all routes.
func NewServer(tx *db.TxManager) *Server {
	s := &Server{
		tx:     tx,
		router: chi.NewRouter(),
	}
	s.registerRoutes()
	return s
}

// ServeHTTP lets Server satisfy http.Handler, delegating to its router.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}
