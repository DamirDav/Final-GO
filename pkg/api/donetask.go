package api

import (
	"Final-GO/pkg/db"
	"Final-GO/pkg/nextdate"
	"net/http"
	"time"
)

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		// 400: Клиент не прислал ID
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	// 1. Получаем задачу, чтобы проверить правило repeat
	task, err := db.TaskByID(id)
	if err != nil {
		// 404/400: Задача не найдена (клиент прислал неверный ID)
		writeJson(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}

	// 2. Если repeat пустой — удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			// 500: Ошибка БД при удалении
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
	} else {
		// 3. Если repeat есть — считаем следующую дату
		now := time.Now()
		next, err := nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			// 400: Ошибка в логике расчета даты (неверное правило)
			writeJson(w, map[string]string{"error": "Ошибка расчета даты: " + err.Error()}, http.StatusBadRequest)
			return
		}
		// Обновляем дату в базе
		err = db.UpdateTaskDate(id, next)
		if err != nil {
			// 500: Ошибка БД при обновлении
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
	}

	// 200: Всё успешно
	writeJson(w, map[string]interface{}{}, http.StatusOK)
}
