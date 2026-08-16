package service_test

import (
	"context"
	"path/filepath"
	"testing"

	"todo-api/internal/database"
	"todo-api/internal/repository"
	"todo-api/internal/service"
)

func TestCreateTaskWithoutDueAtDoesNotPanic(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	userService := service.NewUserService(userRepo)
	taskService := service.NewTaskService(taskRepo, userRepo)

	user, err := userService.CreateUser(context.Background(), "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	task, err := taskService.CreateTask(context.Background(), service.CreateTaskInput{
		UserID:   user.ID,
		Title:    "no due date",
		Priority: "low",
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if task.DueAt != nil {
		t.Fatalf("due_at = %v, want nil", *task.DueAt)
	}
}
