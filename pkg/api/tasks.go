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
		// 500: Ошибка на стороне сервера при запросе к БД
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	// 200: Список успешно получен
	writeJson(w, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)
}
