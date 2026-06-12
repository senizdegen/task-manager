package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)
func NewRouter(h *TaskHandler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger) //logs each request
	r.Use(middleware.Recoverer) //panic in handler will not stop server

	r.Route("/tasks", func(r chi.Router){
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})

	return r
}