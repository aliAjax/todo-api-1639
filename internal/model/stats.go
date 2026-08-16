package model

func AllTaskPriorities() []string {
	return []string{TaskPriorityLow, TaskPriorityMedium, TaskPriorityHigh}
}

func NewStats() Stats {
	return Stats{
		ByPriority: map[string]int64{
			TaskPriorityLow:    0,
			TaskPriorityMedium: 0,
			TaskPriorityHigh:   0,
		},
	}
}

type Stats struct {
	Total      int64            `json:"total"`
	Pending    int64            `json:"pending"`
	Completed  int64            `json:"completed"`
	ByPriority map[string]int64 `json:"by_priority"`
}
