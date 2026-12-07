package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"task-catalog-api/internal/events"
	"task-catalog-api/internal/model"
	"task-catalog-api/internal/repository"
	"task-catalog-api/internal/retry"
	"time"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
)

type Service struct {
	users      repository.UserRepository
	categories repository.CategoryRepository
	tasks      repository.TaskRepository
	publisher  Publisher
	policy     retry.Policy
}

func NewService(
	users repository.UserRepository,
	categories repository.CategoryRepository,
	tasks repository.TaskRepository,
	opts ...Option,
) *Service {
	s := &Service{
		users:      users,
		categories: categories,
		tasks:      tasks,
		policy:     retry.Policy{Attempts: 3, Delay: 200 * time.Millisecond},
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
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

	created, err := s.tasks.CreateTask(ctx, task)
	if err == nil {
		s.emit(ctx, events.Event{TaskID: created.ID, Kind: "task.created", Status: created.Status})
	}
	return created, err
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

	err := s.tasks.UpdateTaskStatus(ctx, id, status)
	if err == nil {
		s.emit(ctx, events.Event{TaskID: id, Kind: "task.status_changed", Status: status})
	}
	return err
}

func (s *Service) DeleteTask(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	err := s.tasks.DeleteTask(ctx, id)
	if err == nil {
		s.emit(ctx, events.Event{TaskID: id, Kind: "task.deleted"})
	}
	return err
}

// Publisher sends task-domain events. The repository remains the source of truth.
type Publisher interface {
	Publish(context.Context, events.Event) error
}
type Option func(*Service)

func WithPublisher(p Publisher) Option      { return func(s *Service) { s.publisher = p } }
func WithRetryPolicy(p retry.Policy) Option { return func(s *Service) { s.policy = p } }
func (s *Service) emit(ctx context.Context, e events.Event) {
	if s.publisher == nil {
		return
	}
	e.OccurredAt = time.Now().UTC()
	if err := s.policy.Do(ctx, func(ctx context.Context) error { return s.publisher.Publish(ctx, e) }); err != nil {
		// The DB operation has already succeeded. Do not retry the DB write.
		log.Printf("Kafka publication failed for task %d (%s): %v", e.TaskID, e.Kind, err)
	}
}
