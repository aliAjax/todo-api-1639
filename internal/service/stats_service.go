package service

import (
	"context"

	"todo-api/internal/model"
	"todo-api/internal/repository"
)

type StatsService struct {
	stats *repository.StatsRepository
	users *repository.UserRepository
}

func NewStatsService(stats *repository.StatsRepository, users *repository.UserRepository) *StatsService {
	return &StatsService{stats: stats, users: users}
}

func (s *StatsService) Stats(ctx context.Context, userID int64) (model.Stats, error) {
	if userID > 0 {
		exists, err := s.users.Exists(ctx, userID)
		if err != nil {
			return model.Stats{}, err
		}
		if !exists {
			return model.Stats{}, ErrUserNotFound
		}
	}
	stats, err := s.loadStatsConcurrently(ctx, userID)
	if err != nil {
		return model.Stats{}, err
	}
	ensurePriorityBuckets(&stats)
	return stats, nil
}

func ensurePriorityBuckets(stats *model.Stats) {
	if stats.ByPriority == nil {
		stats.ByPriority = map[string]int64{}
	}
	for _, priority := range model.AllTaskPriorities() {
		if _, ok := stats.ByPriority[priority]; !ok {
			stats.ByPriority[priority] = 0
		}
	}
}
