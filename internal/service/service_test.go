package service

import (
	"context"
	"testing"

	"task-catalog-api/internal/model"

	"github.com/stretchr/testify/require"
)

func TestCreateUser_InvalidInput(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateUser(context.Background(), model.User{
		Name:  "",
		Email: "",
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestCreateUser_EmptyName(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateUser(context.Background(), model.User{
		Name:  "",
		Email: "test@example.com",
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestCreateUser_EmptyEmail(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateUser(context.Background(), model.User{
		Name:  "Ali",
		Email: "",
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestCreateCategory_InvalidInput(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateCategory(context.Background(), model.Category{
		Name: "",
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestCreateTask_InvalidTitle(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateTask(context.Background(), model.Task{
		Title:      "",
		UserID:     1,
		CategoryID: 1,
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestCreateTask_InvalidUserID(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateTask(context.Background(), model.Task{
		Title:      "Test task",
		UserID:     0,
		CategoryID: 1,
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestCreateTask_InvalidCategoryID(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.CreateTask(context.Background(), model.Task{
		Title:      "Test task",
		UserID:     1,
		CategoryID: 0,
	})

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestGetUserByID_InvalidID(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.GetUserByID(context.Background(), 0)

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestGetTaskByID_InvalidID(t *testing.T) {
	s := NewService(nil, nil, nil)

	_, err := s.GetTaskByID(context.Background(), 0)

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestUpdateTaskStatus_InvalidID(t *testing.T) {
	s := NewService(nil, nil, nil)

	err := s.UpdateTaskStatus(context.Background(), 0, "done")

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestUpdateTaskStatus_InvalidStatus(t *testing.T) {
	s := NewService(nil, nil, nil)

	err := s.UpdateTaskStatus(context.Background(), 1, "wrong_status")

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestUpdateTaskStatus_ValidStatuses(t *testing.T) {
	validStatuses := []string{"new", "in_progress", "done"}

	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			mockTasks := &mockTaskRepository{}
			s := NewService(nil, nil, mockTasks)

			err := s.UpdateTaskStatus(context.Background(), 1, status)

			require.NoError(t, err)
		})
	}
}

func TestDeleteTask_InvalidID(t *testing.T) {
	s := NewService(nil, nil, nil)

	err := s.DeleteTask(context.Background(), 0)

	require.ErrorIs(t, err, ErrInvalidInput)
}

func TestDeleteTask_ValidID(t *testing.T) {
	mockTasks := &mockTaskRepository{}
	s := NewService(nil, nil, mockTasks)

	err := s.DeleteTask(context.Background(), 1)

	require.NoError(t, err)
}

type mockTaskRepository struct{}

func (m *mockTaskRepository) CreateTask(ctx context.Context, task model.Task) (model.Task, error) {
	task.ID = 1
	task.Status = "new"
	return task, nil
}

func (m *mockTaskRepository) GetAllTasks(ctx context.Context) ([]model.Task, error) {
	return []model.Task{
		{
			ID:         1,
			Title:      "Test task",
			Status:     "new",
			UserID:     1,
			CategoryID: 1,
		},
	}, nil
}

func (m *mockTaskRepository) GetTaskByID(ctx context.Context, id int64) (model.Task, error) {
	return model.Task{
		ID:         id,
		Title:      "Test task",
		Status:     "new",
		UserID:     1,
		CategoryID: 1,
	}, nil
}

func (m *mockTaskRepository) UpdateTaskStatus(ctx context.Context, id int64, status string) error {
	return nil
}

func (m *mockTaskRepository) DeleteTask(ctx context.Context, id int64) error {
	return nil
}