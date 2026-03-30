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
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	// 1. Получаем задачу, чтобы проверить правило repeat
	task, err := db.TaskByID(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "Задача не найдена"})
		return
	}

	// 2. Если repeat пустой — удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	} else {
		// 3. Если repeat есть — считаем следующую дату
		now := time.Now()
		next, err := nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJson(w, map[string]string{"error": "Ошибка расчета даты: " + err.Error()})
			return
		}
		// Обновляем дату в базе
		err = db.UpdateTaskDate(id, next)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJson(w, map[string]interface{}{})
}
