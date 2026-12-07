package repository

import (
	"context"
	"task-catalog-api/internal/model"
)

type UserRepository interface {
	Create(ctx context.Context, user model.User) (model.User, error)
	GetAll(ctx context.Context) ([]model.User, error)
	GetByID(ctx context.Context, id int64) (model.User, error)
}

type CategoryRepository interface {
	CreateCategory(ctx context.Context, category model.Category) (model.Category, error)
	GetAllCategories(ctx context.Context) ([]model.Category, error)
}

type TaskRepository interface {
	CreateTask(ctx context.Context, task model.Task) (model.Task, error)
	GetAllTasks(ctx context.Context) ([]model.Task, error)
	GetTaskByID(ctx context.Context, id int64) (model.Task, error)
	UpdateTaskStatus(ctx context.Context, id int64, status string) error
	DeleteTask(ctx context.Context, id int64) error
}
