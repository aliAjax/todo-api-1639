package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"todo-api/internal/database"
	"todo-api/internal/repository"
	"todo-api/internal/service"
)

func TestMissingTaskReturnsServiceNotFoundSentinel(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo, userRepo)

	_, err = taskService.GetTask(context.Background(), 999)
	if !errors.Is(err, service.ErrTaskNotFound) {
		t.Fatalf("error = %v, want service.ErrTaskNotFound", err)
	}
}

func TestMissingUserReturnsServiceNotFoundSentinel(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)

	_, err = userService.GetUser(context.Background(), 999)
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("error = %v, want service.ErrUserNotFound", err)
	}
}
