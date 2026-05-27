package service

import (
	"context"
	"errors"
	"strings"
	"task-catalog-api/internal/model"
	"task-catalog-api/internal/repository"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)

type Service struct {
	users      repository.UserRepository
	categories repository.CategoryRepository
	tasks      repository.TaskRepository
}

func NewService(
	users repository.UserRepository,
	categories repository.CategoryRepository,
	tasks repository.TaskRepository,
) *Service {
	return &Service{
		users:      users,
		categories: categories,
		tasks:      tasks,
	}
}

// Users

func (s *Service) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	if strings.TrimSpace(user.Name) == "" || strings.TrimSpace(user.Email) == "" {
		return model.User{}, ErrInvalidInput
	}

	return s.users.Create(ctx, user)
}

func (s *Service) GetUsers(ctx context.Context) ([]model.User, error) {
	return s.users.GetAll(ctx)
}

func (s *Service) GetUserByID(ctx context.Context, id int64) (model.User, error) {
	if id <= 0 {
		return model.User{}, ErrInvalidInput
	}

	return s.users.GetByID(ctx, id)
}

// Categories

func (s *Service) CreateCategory(ctx context.Context, category model.Category) (model.Category, error) {
	if strings.TrimSpace(category.Name) == "" {
		return model.Category{}, ErrInvalidInput
	}

	return s.categories.CreateCategory(ctx, category)
}

func (s *Service) GetCategories(ctx context.Context) ([]model.Category, error) {
	return s.categories.GetAllCategories(ctx)
}

// Tasks

func (s *Service) CreateTask(ctx context.Context, task model.Task) (model.Task, error) {
	if strings.TrimSpace(task.Title) == "" {
		return model.Task{}, ErrInvalidInput
	}

	if task.UserID <= 0 || task.CategoryID <= 0 {
		return model.Task{}, ErrInvalidInput
	}

	return s.tasks.CreateTask(ctx, task)
}

func (s *Service) GetTasks(ctx context.Context) ([]model.Task, error) {
	return s.tasks.GetAllTasks(ctx)
}

func (s *Service) GetTaskByID(ctx context.Context, id int64) (model.Task, error) {
	if id <= 0 {
		return model.Task{}, ErrInvalidInput
	}

	return s.tasks.GetTaskByID(ctx, id)
}

func (s *Service) UpdateTaskStatus(ctx context.Context, id int64, status string) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	if status != "new" && status != "in_progress" && status != "done" {
		return ErrInvalidInput
	}

	return s.tasks.UpdateTaskStatus(ctx, id, status)
}

func (s *Service) DeleteTask(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.tasks.DeleteTask(ctx, id)
}