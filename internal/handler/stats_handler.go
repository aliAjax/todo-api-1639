package handler

import (
	"net/http"
	"strconv"

	"todo-api/internal/service"
)

type StatsHandler struct {
	stats *service.StatsService
}

func NewStatsHandler(stats *service.StatsService) *StatsHandler {
	return &StatsHandler{stats: stats}
}

func (h *StatsHandler) Stats(w http.ResponseWriter, r *http.Request) {
	var userID int64
	var err error
	if raw := r.URL.Query().Get("user_id"); raw != "" {
		userID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || userID <= 0 {
			writeError(w, http.StatusBadRequest, "user_id must be a positive integer")
			return
		}
	}

	stats, err := h.stats.Stats(r.Context(), userID)
	if err != nil {
		respondError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, stats)
}
