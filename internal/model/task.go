package model

const (
	TaskStatusPending   = "pending"
	TaskStatusCompleted = "completed"

	TaskPriorityLow    = "low"
	TaskPriorityMedium = "medium"
	TaskPriorityHigh   = "high"
)

type Task struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"user_id"`
	Title     string  `json:"title"`
	Status    string  `json:"status"`
	Priority  string  `json:"priority"`
	DueAt     *string `json:"due_at,omitempty"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func (t Task) DueAtDisplay() string {
	if t.DueAt == nil {
		return ""
	}
	return *t.DueAt
}

type TaskFilter struct {
	UserID   int64
	Status   string
	Priority string
}
