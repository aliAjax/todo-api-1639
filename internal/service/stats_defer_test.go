package service_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"todo-api/internal/database"
	"todo-api/internal/model"
	"todo-api/internal/repository"
	"todo-api/internal/service"
)

func TestStatsWithMultiplePriorityRowsClosesRowsBetweenQueries(t *testing.T) {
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
	for _, priority := range []string{
		model.TaskPriorityLow,
		model.TaskPriorityMedium,
		model.TaskPriorityHigh,
	} {
		if _, err := taskService.CreateTask(context.Background(), service.CreateTaskInput{
			UserID:   user.ID,
			Title:    priority,
			Priority: priority,
		}); err != nil {
			t.Fatalf("create task %s: %v", priority, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	stats, err := statsService.Stats(ctx, user.ID)
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}
	if stats.ByPriority[model.TaskPriorityHigh] != 1 {
		t.Fatalf("high priority count = %d, want 1", stats.ByPriority[model.TaskPriorityHigh])
	}
}
