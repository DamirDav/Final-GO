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
		// 400: Ошибка в формате присланных данных
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	// 2. Проверяем наличие ID (обязательно для PUT)
	if task.ID == "" {
		// 400: Клиент не указал ID задачи для обновления
		writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"}, http.StatusBadRequest)
		return
	}

	// 3. Проверяем заголовок
	if task.Title == "" {
		// 400: Пустой заголовок
		writeJson(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	// 4. Проверяем и корректируем дату (как при добавлении)
	now := time.Now().Truncate(24 * time.Hour)
	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		// 400: Кривой формат даты
		writeJson(w, map[string]string{"error": "Дата представлена в неверном формате"}, http.StatusBadRequest)
		return
	}

	// Если дата в прошлом — корректируем её через NextDate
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

	// 5. Вызываем функцию обновления в базе данных
	if err := db.UpdateTask(task); err != nil {
		// 500: Ошибка на стороне базы данных
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	// 6. При успехе возвращаем пустой JSON {} и статус 200
	writeJson(w, map[string]interface{}{}, http.StatusOK)
}
