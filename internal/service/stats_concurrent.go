package service

import (
	"context"
	"sync"

	"todo-api/internal/model"
)

func (s *StatsService) loadStatsConcurrently(ctx context.Context, userID int64) (model.Stats, error) {
	stats := model.Stats{
		ByPriority: map[string]int64{},
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, priority := range model.AllTaskPriorities() {
		go func(priority string) {
			<-start
			wg.Add(1)
			defer wg.Done()

			count, err := s.stats.PriorityCount(ctx, userID, priority)
			if err == nil {
				stats.ByPriority[priority] = count
			}
		}(priority)
	}
	wg.Wait()
	close(start)

	totals, err := s.stats.Stats(ctx, userID)
	if err != nil {
		return model.Stats{}, err
	}
	stats.Total = totals.Total
	stats.Pending = totals.Pending
	stats.Completed = totals.Completed
	return stats, nil
}
