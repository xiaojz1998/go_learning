package httptransport

import (
	"log"
	"net/http"

	"github.com/xiaojz1998/go_learning/projects/task-api/internal/middleware"
)

func NewRouter(logger *log.Logger, handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.Health)
	mux.HandleFunc("/tasks", handler.Tasks)
	mux.HandleFunc("/tasks/", handler.TaskByID)

	return chain(
		mux,
		middleware.RequestID,
		middleware.Logging(logger),
		middleware.Recover(logger),
	)
}

func chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
