package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/RakhimovAns/task/internal/logging"
	"github.com/RakhimovAns/task/internal/model"
	"github.com/RakhimovAns/task/internal/service"
)

type Handler struct {
	svc    *service.TaskService
	logger *logging.AsyncLogger
	mux    *http.ServeMux
}

func NewHandler(svc *service.TaskService, logger *logging.AsyncLogger) *Handler {
	h := &Handler{svc: svc, logger: logger, mux: http.NewServeMux()}
	h.registerRoutes()
	return h
}

func (h *Handler) Router() http.Handler { return h.mux }

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("/tasks", h.tasksRoot)
	h.mux.HandleFunc("/tasks/", h.taskByID)
}

func (h *Handler) tasksRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.handleListTasks(w, r)
	case http.MethodPost:
		h.handleCreateTask(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) taskByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}

	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	res, err := h.svc.GetByID(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("status")
	var statusPtr *model.Status
	if q != "" {
		st := model.Status(q)
		statusPtr = &st
	}

	res, err := h.svc.List(statusPtr)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	var input struct {
		Title  string       `json:"title"`
		Status model.Status `json:"status"`
	}

	if err := json.Unmarshal(body, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	task := &model.Task{Title: input.Title, Status: input.Status}
	created, err := h.svc.Create(task)
	if err != nil {
		status := http.StatusBadRequest
		if !isValidationError(err) {
			status = http.StatusInternalServerError
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func isValidationError(err error) bool {
	return errors.Is(err, errors.New("title is required")) || strings.Contains(err.Error(), "invalid status")
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
