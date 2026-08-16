package handler

import "net/http"

type Handlers struct {
	Task  *TaskHandler
	User  *UserHandler
	Stats *StatsHandler
}

func NewHandlers(task *TaskHandler, user *UserHandler, stats *StatsHandler) *Handlers {
	return &Handlers{Task: task, User: user, Stats: stats}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeSuccess(w, http.StatusOK, map[string]string{"status": "ok"})
}
