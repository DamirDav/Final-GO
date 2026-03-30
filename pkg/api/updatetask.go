package api

import (
	"Final-GO/pkg/db"
	"Final-GO/pkg/nextdate"
	"encoding/json"
	"net/http"
	"time"
)

// UpdateTaskHandler обрабатывает изменение задачи (PUT /api/task)
func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	// 1. Десериализуем JSON
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"})
		return
	}

	// 2. Проверяем наличие ID (обязательно для PUT)
	if task.ID == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"})
		return
	}

	// 3. Проверяем заголовок
	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	// 4. Проверяем и корректируем дату (как при добавлении)
	now := time.Now().Truncate(24 * time.Hour)
	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "Дата представлена в неверном формате"})
		return
	}

	// Если дата в прошлом — корректируем её через NextDate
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

	// 5. Вызываем функцию обновления в базе данных
	if err := db.UpdateTask(task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	// 6. При успехе возвращаем пустой JSON {}
	writeJson(w, map[string]interface{}{})
}
