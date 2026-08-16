package handler

import (
	"net/http"
	"strconv"

	"todo-api/internal/model"
	"todo-api/internal/service"
)

type TaskHandler struct {
	tasks *service.TaskService
}

func NewTaskHandler(tasks *service.TaskService) *TaskHandler {
	return &TaskHandler{tasks: tasks}
}

type createTaskRequest struct {
	UserID   int64  `json:"user_id"`
	Title    string `json:"title"`
	Priority string `json:"priority"`
	DueAt    string `json:"due_at"`
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.tasks.CreateTask(r.Context(), service.CreateTaskInput{
		UserID:   req.UserID,
		Title:    req.Title,
		Priority: req.Priority,
		DueAt:    req.DueAt,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	_ = task.DueAtDisplay()
	writeSuccess(w, http.StatusCreated, task)
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r)
	if !ok {
		return
	}

	task, err := h.tasks.GetTask(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, task)
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := model.TaskFilter{}
	var err error

	if raw := r.URL.Query().Get("user_id"); raw != "" {
		filter.UserID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || filter.UserID <= 0 {
			writeError(w, http.StatusBadRequest, "user_id must be a positive integer")
			return
		}
	}
	filter.Status = r.URL.Query().Get("status")
	filter.Priority = r.URL.Query().Get("priority")

	tasks, err := h.tasks.ListTasks(r.Context(), filter)
	if err != nil {
		respondError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, listData[any]{Items: toAnySlice(tasks), Total: len(tasks)})
}

type updateTaskRequest struct {
	Title    *string `json:"title"`
	Priority *string `json:"priority"`
	Status   *string `json:"status"`
	DueAt    *string `json:"due_at"`
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r)
	if !ok {
		return
	}

	var req updateTaskRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.tasks.UpdateTask(r.Context(), id, service.UpdateTaskInput{
		Title:    req.Title,
		Priority: req.Priority,
		Status:   req.Status,
		DueAt:    req.DueAt,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, task)
}

func (h *TaskHandler) Complete(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r)
	if !ok {
		return
	}

	task, err := h.tasks.CompleteTask(r.Context(), id)
	if err != nil {
		respondError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parsePositiveID(w, r)
	if !ok {
		return
	}

	if err := h.tasks.DeleteTask(r.Context(), id); err != nil {
		respondError(w, err)
		return
	}
	writeSuccess(w, http.StatusOK, map[string]int64{"id": id})
}

func parsePositiveID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}
