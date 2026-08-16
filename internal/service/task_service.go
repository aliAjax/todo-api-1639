package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"todo-api/internal/model"
	"todo-api/internal/repository"
)

type TaskService struct {
	tasks *repository.TaskRepository
	users *repository.UserRepository
}

func NewTaskService(tasks *repository.TaskRepository, users *repository.UserRepository) *TaskService {
	return &TaskService{tasks: tasks, users: users}
}

type CreateTaskInput struct {
	UserID   int64
	Title    string
	Priority string
	DueAt    string
}

type UpdateTaskInput struct {
	Title    *string
	Priority *string
	Status   *string
	DueAt    *string
}

func (s *TaskService) CreateTask(ctx context.Context, input CreateTaskInput) (model.Task, error) {
	if input.UserID <= 0 {
		return model.Task{}, newValidationError("user_id is required and must be positive")
	}

	title, err := normalizeTitle(input.Title)
	if err != nil {
		return model.Task{}, err
	}
	priority, err := normalizePriority(input.Priority)
	if err != nil {
		return model.Task{}, err
	}
	dueAt, err := normalizeDueAt(input.DueAt)
	if err != nil {
		return model.Task{}, err
	}

	exists, err := s.users.Exists(ctx, input.UserID)
	if err != nil {
		return model.Task{}, err
	}
	if !exists {
		return model.Task{}, ErrUserNotFound
	}

	now := time.Now().UTC().Format(time.RFC3339)
	task := model.Task{
		UserID:    input.UserID,
		Title:     title,
		Status:    model.TaskStatusPending,
		Priority:  priority,
		DueAt:     dueAt,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_ = task.DueAtDisplay()
	return s.tasks.Create(ctx, task)
}

func (s *TaskService) GetTask(ctx context.Context, id int64) (model.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if errors.Is(err, repository.ErrTaskNotFound) {
		return model.Task{}, ErrTaskNotFound
	}
	return task, err
}

func (s *TaskService) ListTasks(ctx context.Context, filter model.TaskFilter) ([]model.Task, error) {
	if filter.UserID < 0 {
		return nil, newValidationError("user_id must not be negative")
	}
	if filter.Status != "" {
		status, err := normalizeStatus(filter.Status)
		if err != nil {
			return nil, err
		}
		filter.Status = status
	}
	if filter.Priority != "" {
		priority, err := normalizePriority(filter.Priority)
		if err != nil {
			return nil, err
		}
		filter.Priority = priority
	}
	return s.tasks.List(ctx, filter)
}

func (s *TaskService) UpdateTask(ctx context.Context, id int64, input UpdateTaskInput) (model.Task, error) {
	if input.Title == nil && input.Priority == nil && input.Status == nil && input.DueAt == nil {
		return model.Task{}, newValidationError("at least one field must be provided")
	}

	task, err := s.GetTask(ctx, id)
	if err != nil {
		return model.Task{}, err
	}

	if input.Title != nil {
		title, err := normalizeTitle(*input.Title)
		if err != nil {
			return model.Task{}, err
		}
		task.Title = title
	}
	if input.Priority != nil {
		priority, err := normalizePriority(*input.Priority)
		if err != nil {
			return model.Task{}, err
		}
		task.Priority = priority
	}
	if input.Status != nil {
		status, err := normalizeStatus(*input.Status)
		if err != nil {
			return model.Task{}, err
		}
		task.Status = status
	}
	if input.DueAt != nil {
		dueAt, err := normalizeDueAt(*input.DueAt)
		if err != nil {
			return model.Task{}, err
		}
		task.DueAt = dueAt
	}

	task.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.tasks.Update(ctx, task); err != nil {
		return model.Task{}, err
	}
	return task, nil
}

func (s *TaskService) CompleteTask(ctx context.Context, id int64) (model.Task, error) {
	task, err := s.GetTask(ctx, id)
	if err != nil {
		return model.Task{}, err
	}
	task.Status = model.TaskStatusCompleted
	task.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := s.tasks.Update(ctx, task); err != nil {
		return model.Task{}, err
	}
	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id int64) error {
	err := s.tasks.Delete(ctx, id)
	if errors.Is(err, repository.ErrTaskNotFound) {
		return ErrTaskNotFound
	}
	return err
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", newValidationError("title is required")
	}
	if utf8.RuneCountInString(title) > 500 {
		return "", newValidationError("title must not exceed 500 characters")
	}
	return title, nil
}

func normalizePriority(priority string) (string, error) {
	priority = strings.ToLower(strings.TrimSpace(priority))
	if priority == "" {
		return model.TaskPriorityMedium, nil
	}
	switch priority {
	case model.TaskPriorityLow, model.TaskPriorityMedium, model.TaskPriorityHigh:
		return priority, nil
	default:
		return "", newValidationError("priority must be one of low, medium, high")
	}
}

func normalizeStatus(status string) (string, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" {
		return model.TaskStatusPending, nil
	}
	switch status {
	case model.TaskStatusPending, model.TaskStatusCompleted:
		return status, nil
	default:
		return "", newValidationError("status must be one of pending, completed")
	}
}

func normalizeDueAt(value string) (*string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	var parsed time.Time
	var err error
	if parsed, err = time.Parse(time.RFC3339, value); err != nil {
		if parsed, err = time.Parse("2006-01-02", value); err != nil {
			return nil, newValidationError("due_at must be RFC3339 or YYYY-MM-DD")
		}
		parsed = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, time.UTC)
	}

	normalized := parsed.UTC().Format(time.RFC3339)
	return &normalized, nil
}
