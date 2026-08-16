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

	for _, priority := range model.AllTaskPriorities() {
		priorityQuery := `
			SELECT COUNT(*)
			FROM todos
			WHERE ` + where + ` AND priority = ?
		`
		queryArgs := append(append([]any{}, args...), priority)
		rows, err := r.db.QueryContext(ctx, priorityQuery, queryArgs...)
		if err != nil {
			return model.Stats{}, err
		}

		if rows.Next() {
			var count int64
			if err := rows.Scan(&count); err != nil {
				_ = rows.Close()
				return model.Stats{}, err
			}
			stats.ByPriority[priority] = count
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return model.Stats{}, err
		}
		if err := rows.Close(); err != nil {
			return model.Stats{}, err
		}
	}

	return stats, nil
}
