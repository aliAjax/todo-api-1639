package router

import (
	"net/http"

	"todo-api/internal/handler"
	"todo-api/internal/middleware"
)

func New(handlers *handler.Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Health)

	mux.HandleFunc("POST /api/v1/users", handlers.User.Create)
	mux.HandleFunc("GET /api/v1/users", handlers.User.List)
	mux.HandleFunc("GET /api/v1/users/{id}", handlers.User.Get)

	mux.HandleFunc("POST /api/v1/todos", handlers.Task.Create)
	mux.HandleFunc("GET /api/v1/todos", handlers.Task.List)
	mux.HandleFunc("GET /api/v1/todos/{id}", handlers.Task.Get)
	mux.HandleFunc("PATCH /api/v1/todos/{id}", handlers.Task.Update)
	mux.HandleFunc("POST /api/v1/todos/{id}/complete", handlers.Task.Complete)
	mux.HandleFunc("DELETE /api/v1/todos/{id}", handlers.Task.Delete)

	mux.HandleFunc("GET /api/v1/stats", handlers.Stats.Stats)

	return middleware.Recover(middleware.Log(mux))
}
