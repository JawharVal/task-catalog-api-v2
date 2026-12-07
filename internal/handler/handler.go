package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"task-catalog-api/internal/generic"
	"task-catalog-api/internal/model"
	"task-catalog-api/internal/service"
)

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	r := http.NewServeMux()

	r.HandleFunc("POST /users", h.createUser)
	r.HandleFunc("GET /users", h.getUsers)
	r.HandleFunc("GET /users/{id}", h.getUserByID)

	r.HandleFunc("POST /categories", h.createCategory)
	r.HandleFunc("GET /categories", h.getCategories)

	r.HandleFunc("POST /tasks", h.createTask)
	r.HandleFunc("GET /tasks", h.getTasks)
	r.HandleFunc("GET /tasks/{id}", h.getTaskByID)
	r.HandleFunc("PATCH /tasks/{id}/status", h.updateTaskStatus)
	r.HandleFunc("DELETE /tasks/{id}", h.deleteTask)

	return r
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, service.ErrInvalidInput
	}
	return id, nil
}

// Users

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	user, err := h.service.CreateUser(r.Context(), model.User{
		Name:  req.Name,
		Email: req.Email,
	})

	if err != nil {
		log.Println("create user error:", err)
		writeCreateError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *Handler) getUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetUsers(r.Context())
	if err != nil {
		log.Println("get users error:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if name := strings.ToLower(r.URL.Query().Get("name")); name != "" {
		users = generic.Filter(users, func(u model.User) bool { return strings.Contains(strings.ToLower(u.Name), name) })
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *Handler) getUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	user, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		log.Println("get user error:", err)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "user not found")
		} else {
			writeError(w, 500, "internal error")
		}
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// Categories

func (h *Handler) createCategory(w http.ResponseWriter, r *http.Request) {
	var req CreateCategoryRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	category, err := h.service.CreateCategory(r.Context(), model.Category{
		Name: req.Name,
	})

	if err != nil {
		log.Println("create category error:", err)
		writeCreateError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, category)
}

func (h *Handler) getCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetCategories(r.Context())
	if err != nil {
		log.Println("get categories error:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, categories)
}

// Tasks

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	task, err := h.service.CreateTask(r.Context(), model.Task{
		Title:       req.Title,
		Description: req.Description,
		UserID:      req.UserID,
		CategoryID:  req.CategoryID,
	})

	if err != nil {
		log.Println("create task error:", err)
		writeCreateError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, task)
}

func (h *Handler) getTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.GetTasks(r.Context())
	if err != nil {
		log.Println("get tasks error:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	if status := r.URL.Query().Get("status"); status != "" {
		tasks = generic.Filter(tasks, func(t model.Task) bool { return t.Status == status })
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (h *Handler) getTaskByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	task, err := h.service.GetTaskByID(r.Context(), id)
	if err != nil {
		log.Println("get task error:", err)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "task not found")
		} else {
			writeError(w, 500, "internal error")
		}
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *Handler) updateTaskStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req UpdateTaskStatusRequest

	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	err = h.service.UpdateTaskStatus(r.Context(), id, req.Status)
	if err != nil {
		log.Println("update task status error:", err)

		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "task not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "invalid request or database constraint")
			return
		}

		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "status updated",
	})
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.service.DeleteTask(r.Context(), id)
	if err != nil {
		log.Println("delete task error:", err)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// SQLState is implemented by the PostgreSQL driver; do not leak SQL details.
func writeCreateError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrInvalidInput) {
		writeError(w, 400, "invalid input")
		return
	}
	var state interface{ SQLState() string }
	if errors.As(err, &state) {
		switch state.SQLState() {
		case "23505":
			writeError(w, 409, "record already exists")
			return
		case "23503", "23502", "23514":
			writeError(w, 400, "invalid reference or constraint")
			return
		}
	}
	writeError(w, 500, "internal error")
}
