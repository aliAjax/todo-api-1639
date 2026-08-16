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

	type priorityResult struct {
		priority string
		count    int64
	}

	priorities := model.AllTaskPriorities()

	// Register every worker with the WaitGroup before launching, so wg.Wait()
	// cannot return before all workers have completed.
	var wg sync.WaitGroup
	wg.Add(len(priorities))

	// start coordinates the concurrent fan-out: every worker blocks until the
	// gate is opened, then they all run in parallel. Closing happens after
	// every worker is registered, so no worker is missed.
	start := make(chan struct{})
	results := make(chan priorityResult, len(priorities))
	for _, priority := range priorities {
		go func(priority string) {
			defer wg.Done()

			<-start

			count, err := s.stats.PriorityCount(ctx, userID, priority)
			if err == nil {
				results <- priorityResult{priority: priority, count: count}
			}
		}(priority)
	}
	close(start)
	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		stats.ByPriority[result.priority] = result.count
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
