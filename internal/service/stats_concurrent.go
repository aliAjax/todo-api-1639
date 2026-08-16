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

	var wg sync.WaitGroup
	var mu sync.Mutex
	errCh := make(chan error, len(model.AllTaskPriorities()))
	for _, priority := range model.AllTaskPriorities() {
		wg.Add(1)
		go func(priority string) {
			defer wg.Done()

			count, err := s.stats.PriorityCount(ctx, userID, priority)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			stats.ByPriority[priority] = count
			mu.Unlock()
		}(priority)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return model.Stats{}, err
		}
	}

	totals, err := s.stats.Stats(ctx, userID)
	if err != nil {
		return model.Stats{}, err
	}
	stats.Total = totals.Total
	stats.Pending = totals.Pending
	stats.Completed = totals.Completed
	return stats, nil
}
