package repository

import (
	"context"
	"database/sql"

	"todo-api/internal/model"
)

type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) PriorityCount(ctx context.Context, userID int64, priority string) (int64, error) {
	where := "priority = ?"
	args := []any{priority}
	if userID > 0 {
		where += " AND user_id = ?"
		args = append(args, userID)
	}

	query := `
		SELECT COUNT(*)
		FROM todos
		WHERE ` + where

	var count int64
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *StatsRepository) Stats(ctx context.Context, userID int64) (model.Stats, error) {
	stats := model.Stats{
		ByPriority: map[string]int64{
			model.TaskPriorityLow:    0,
			model.TaskPriorityMedium: 0,
			model.TaskPriorityHigh:   0,
		},
	}

	where := "1 = 1"
	args := make([]any, 0, 1)
	if userID > 0 {
		where = "user_id = ?"
		args = append(args, userID)
	}

	countQuery := `
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0)
		FROM todos
		WHERE ` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(
		&stats.Total,
		&stats.Pending,
		&stats.Completed,
	); err != nil {
		return model.Stats{}, err
	}

	priorityQuery := `
		SELECT priority, COUNT(*)
		FROM todos
		WHERE ` + where + `
		GROUP BY priority
	`
	rows, err := r.db.QueryContext(ctx, priorityQuery, args...)
	if err != nil {
		return model.Stats{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var priority string
		var count int64
		if err := rows.Scan(&priority, &count); err != nil {
			return model.Stats{}, err
		}
		stats.ByPriority[priority] = count
	}
	if err := rows.Err(); err != nil {
		return model.Stats{}, err
	}

	return stats, nil
}
