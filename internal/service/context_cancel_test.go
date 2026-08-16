package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"todo-api/internal/database"
	"todo-api/internal/model"
	"todo-api/internal/repository"
	"todo-api/internal/service"
)

func TestListTasksHonorsCanceledContext(t *testing.T) {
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
	if _, err := taskService.CreateTask(context.Background(), service.CreateTaskInput{
		UserID: user.ID,
		Title:  "existing task",
	}); err != nil {
		t.Fatalf("create task: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = taskService.ListTasks(ctx, model.TaskFilter{UserID: user.ID})
	if err == nil {
		t.Fatal("ListTasks returned nil error for canceled context")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}
