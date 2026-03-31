package api

import (
	"Final-GO/pkg/db"
	"Final-GO/pkg/nextdate"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Исправленная функция: теперь принимает статус-код (200, 400, 500)
func writeJson(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status) // Устанавливаем код ДО записи данных
	json.NewEncoder(w).Encode(data)
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		// 400: Ошибка в присланных данных
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		// 400: Клиент не указал заголовок
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	if task.Date == "" {
		task.Date = now.Format(nextdate.DateFormat)
	}

	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		// 400: Неверный формат даты от клиента
		writeJson(w, map[string]string{"error": "Неверный формат даты"}, http.StatusBadRequest)
		return
	}

	if t.Before(now) {
		if task.Repeat == "" {
			task.Date = now.Format(nextdate.DateFormat)
		} else {
			next, err := nextdate.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				// 400: Ошибка в правиле повторения
				writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
				return
			}
			task.Date = next
		}
	}

	id, err := db.AddTask(task)
	if err != nil {
		// 500: Ошибка на стороне сервера (база данных)
		writeJson(w, map[string]string{"error": "Ошибка базы данных"}, http.StatusInternalServerError)
		return
	}

	// 200: Всё успешно создано
	writeJson(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}
