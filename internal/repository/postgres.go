package repository

import (
	"context"
	"database/sql"
	"task-catalog-api/internal/model"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// Users

func (r *PostgresRepository) Create(ctx context.Context, user model.User) (model.User, error) {
	query := `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
	err := r.db.QueryRowContext(ctx, query, user.Name, user.Email).Scan(&user.ID)
	return user, err
}

func (r *PostgresRepository) GetAll(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, email FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, rows.Err()
}

func (r *PostgresRepository) GetByID(ctx context.Context, id int64) (model.User, error) {
	var user model.User
	query := `SELECT id, name, email FROM users WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.Name, &user.Email)
	return user, err
}

// Categories

func (r *PostgresRepository) CreateCategory(ctx context.Context, category model.Category) (model.Category, error) {
	query := `INSERT INTO categories (name) VALUES ($1) RETURNING id`
	err := r.db.QueryRowContext(ctx, query, category.Name).Scan(&category.ID)
	return category, err
}

func (r *PostgresRepository) GetAllCategories(ctx context.Context) ([]model.Category, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM categories ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []model.Category{}
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, rows.Err()
}

// Tasks

func (r *PostgresRepository) CreateTask(ctx context.Context, task model.Task) (model.Task, error) {
	query := `
		INSERT INTO tasks (title, description, user_id, category_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		task.Title,
		task.Description,
		task.UserID,
		task.CategoryID,
	).Scan(&task.ID, &task.Status, &task.CreatedAt)

	return task, err
}

func (r *PostgresRepository) GetAllTasks(ctx context.Context) ([]model.Task, error) {
	query := `
		SELECT id, title, COALESCE(description, ''), status, COALESCE(user_id, 0), COALESCE(category_id, 0), created_at
		FROM tasks
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []model.Task{}
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(
			&t.ID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.UserID,
			&t.CategoryID,
			&t.CreatedAt,
		); err != nil {
			return nil, err
		}

		tasks = append(tasks, t)
	}

	return tasks, rows.Err()
}

func (r *PostgresRepository) GetTaskByID(ctx context.Context, id int64) (model.Task, error) {
	var task model.Task

	query := `
		SELECT id, title, COALESCE(description, ''), status, COALESCE(user_id, 0), COALESCE(category_id, 0), created_at
		FROM tasks
		WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.UserID,
		&task.CategoryID,
		&task.CreatedAt,
	)

	return task, err
}

func (r *PostgresRepository) UpdateTaskStatus(ctx context.Context, id int64, status string) error {
	query := `UPDATE tasks SET status = $1 WHERE id = $2`
	result, err := r.db.ExecContext(ctx, query, status, id)
	return affected(result, err)
}

func (r *PostgresRepository) DeleteTask(ctx context.Context, id int64) error {
	query := `DELETE FROM tasks WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	return affected(result, err)
}
func affected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
