package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/xiaojz1998/go_learning/projects/task-api/internal/middleware"
	"github.com/xiaojz1998/go_learning/projects/task-api/internal/service"
	"github.com/xiaojz1998/go_learning/shared/kit/httputil"
)

type Handler struct {
	service *service.TaskService
}

func NewHandler(service *service.TaskService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeOK(w, map[string]any{
		"service":    "task-api",
		"request_id": middleware.GetRequestID(r.Context()),
	})
}

func (h *Handler) Tasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tasks, err := h.service.List(r.Context())
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeOK(w, tasks)
	case http.MethodPost:
		var input service.CreateTaskInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid json body")
			return
		}
		task, err := h.service.Create(r.Context(), input)
		if errors.Is(err, service.ErrInvalidTitle) {
			httputil.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeCreated(w, task)
	default:
		httputil.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) TaskByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if id == "" || strings.Contains(id, "/") {
		httputil.Error(w, http.StatusNotFound, "task not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		task, err := h.service.Get(r.Context(), id)
		if service.IsNotFound(err) {
			httputil.Error(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeOK(w, task)
	case http.MethodPut:
		var input service.UpdateTaskInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid json body")
			return
		}
		task, err := h.service.Update(r.Context(), id, input)
		if errors.Is(err, service.ErrInvalidTitle) {
			httputil.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if service.IsNotFound(err) {
			httputil.Error(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeOK(w, task)
	case http.MethodDelete:
		err := h.service.Delete(r.Context(), id)
		if service.IsNotFound(err) {
			httputil.Error(w, http.StatusNotFound, err.Error())
			return
		}
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeOK(w, map[string]string{"deleted": id})
	default:
		httputil.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
