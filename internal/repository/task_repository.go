package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"todo-api/internal/model"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(ctx context.Context, task model.Task) (model.Task, error) {
	const query = `
		INSERT INTO todos (user_id, title, status, priority, due_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		task.UserID,
		task.Title,
		task.Status,
		task.Priority,
		nullableString(task.DueAt),
		task.CreatedAt,
		task.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return model.Task{}, ErrUserNotFound
		}
		return model.Task{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Task{}, err
	}
	task.ID = id
	return task, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id int64) (model.Task, error) {
	const query = `
		SELECT id, user_id, title, status, priority, due_at, created_at, updated_at
		FROM todos
		WHERE id = ?
	`
	task, err := scanTask(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Task{}, ErrTaskNotFound
	}
	if err != nil {
		return model.Task{}, fmt.Errorf("query task %d: %w", id, err)
	}
	return task, nil
}

func (r *TaskRepository) List(ctx context.Context, filter model.TaskFilter) ([]model.Task, error) {
	query := `
		SELECT id, user_id, title, status, priority, due_at, created_at, updated_at
		FROM todos
		WHERE 1 = 1
	`
	args := make([]any, 0, 3)

	if filter.UserID > 0 {
		query += " AND user_id = ?"
		args = append(args, filter.UserID)
	}
	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}
	if filter.Priority != "" {
		query += " AND priority = ?"
		args = append(args, filter.Priority)
	}
	query += " ORDER BY id DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]model.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) Update(ctx context.Context, task model.Task) error {
	const query = `
		UPDATE todos
		SET title = ?, status = ?, priority = ?, due_at = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := r.db.ExecContext(
		ctx,
		query,
		task.Title,
		task.Status,
		task.Priority,
		nullableString(task.DueAt),
		task.UpdatedAt,
		task.ID,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func (r *TaskRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM todos WHERE id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func scanTask(scanner rowScanner) (model.Task, error) {
	var task model.Task
	var dueAt sql.NullString
	err := scanner.Scan(
		&task.ID,
		&task.UserID,
		&task.Title,
		&task.Status,
		&task.Priority,
		&dueAt,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		return model.Task{}, err
	}
	if dueAt.Valid {
		value := dueAt.String
		task.DueAt = &value
	}
	return task, nil
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
