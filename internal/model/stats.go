package model

type Stats struct {
	Total      int64            `json:"total"`
	Pending    int64            `json:"pending"`
	Completed  int64            `json:"completed"`
	ByPriority map[string]int64 `json:"by_priority"`
}
