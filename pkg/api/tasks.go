package api

import (
	"Final-GO/pkg/db"
	"net/http"
)

// Структура для ответа фронтенду
type TasksResp struct {
	Tasks []db.Task `json:"tasks"`
}

// GetTasksHandler обрабатывает GET /api/tasks
func GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50) // Просим базу отдать 50 задач
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}
