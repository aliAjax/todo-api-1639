package service_test

import (
	"context"
	"path/filepath"
	"testing"

	"todo-api/internal/database"
	"todo-api/internal/model"
	"todo-api/internal/repository"
	"todo-api/internal/service"
)

func TestStatsServiceReturnsAllPriorityBuckets(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	statsRepo := repository.NewStatsRepository(db)
	userService := service.NewUserService(userRepo)
	taskService := service.NewTaskService(taskRepo, userRepo)
	statsService := service.NewStatsService(statsRepo, userRepo)

	user, err := userService.CreateUser(context.Background(), "Alice", "alice@example.com")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	priorities := []string{
		model.TaskPriorityLow,
		model.TaskPriorityMedium,
		model.TaskPriorityHigh,
	}
	for _, priority := range priorities {
		if _, err := taskService.CreateTask(context.Background(), service.CreateTaskInput{
			UserID:   user.ID,
			Title:    priority,
			Priority: priority,
		}); err != nil {
			t.Fatalf("create task %s: %v", priority, err)
		}
	}

	stats, err := statsService.Stats(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}

	for _, priority := range priorities {
		if got := stats.ByPriority[priority]; got != 1 {
			t.Fatalf("priority %s count = %d, want 1", priority, got)
		}
	}
}
