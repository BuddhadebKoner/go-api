package routes

import (
	"buddhadeb/goapi/internal/handlers"

	"github.com/go-chi/chi/v5"
)

func RegisterUserRoutes(r chi.Router, userHandler *handlers.UserHandler) {
	r.Post("/users", userHandler.Create)
	r.Get("/users", userHandler.GetAll)
	r.Get("/users/{id}", userHandler.GetByID)
}
