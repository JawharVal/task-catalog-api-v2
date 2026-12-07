package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"task-catalog-api/internal/model"
	"task-catalog-api/internal/repository"
	"task-catalog-api/internal/service"
	"testing"
)

type tasks struct {
	repository.TaskRepository
	data []model.Task
}

func (t tasks) GetAllTasks(context.Context) ([]model.Task, error) { return t.data, nil }
func TestTaskFilterHTTP(t *testing.T) {
	h := NewHandler(service.NewService(nil, nil, tasks{data: []model.Task{{ID: 1, Title: "first", Status: "new"}, {ID: 2, Title: "second", Status: "done"}}})).Routes()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/tasks?status=done", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "second") || strings.Contains(w.Body.String(), "first") {
		t.Fatal(w.Code, w.Body.String())
	}
}

// Fixed reproducible workload: real HTTP routing, filtering, and JSON encoding;
// the database is replaced with a deterministic read-only repository.
func TestProfileWorkload(t *testing.T) {
	if testing.Short() {
		t.Skip("profiling workload")
	}
	data := make([]model.Task, 500)
	for i := range data {
		status := "new"
		if i%2 == 0 {
			status = "done"
		}
		data[i] = model.Task{ID: int64(i + 1), Title: "Task for profiling", Status: status, UserID: 1, CategoryID: 1}
	}
	h := NewHandler(service.NewService(nil, nil, tasks{data: data})).Routes()
	for i := 0; i < 10000; i++ {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/tasks?status=done", nil))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
}
