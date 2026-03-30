package api

import (
	"Final-GO/pkg/db"
	"Final-GO/pkg/nextdate"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Вспомогательная функция для JSON-ответов
func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"})
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	if task.Date == "" {
		task.Date = now.Format(nextdate.DateFormat)
	}

	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "Неверный формат даты"})
		return
	}

	if t.Before(now) {
		if task.Repeat == "" {
			task.Date = now.Format(nextdate.DateFormat)
		} else {
			next, err := nextdate.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				writeJson(w, map[string]string{"error": err.Error()})
				return
			}
			task.Date = next
		}
	}

	id, err := db.AddTask(task)
	if err != nil {
		writeJson(w, map[string]string{"error": "Ошибка базы данных"})
		return
	}

	writeJson(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}
