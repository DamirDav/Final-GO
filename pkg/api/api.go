package api

import (
	"Final-GO/pkg/db"
	"Final-GO/pkg/nextdate"
	"net/http"
	"time"
)

// TaskHandler — диспетчер для /api/task
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		UpdateTaskHandler(w, r)
	case http.MethodDelete:
		id := r.FormValue("id")
		if id == "" {
			// 400: Нет ID
			writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
			return
		}
		err := db.DeleteTask(id)
		if err != nil {
			// 500: Ошибка БД
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		// 200: Успешное удаление
		writeJson(w, map[string]interface{}{}, http.StatusOK)
	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

// getTaskHandler — вспомогательная функция для получения одной задачи (GET)
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}
	task, err := db.TaskByID(id)
	if err != nil {
		// 400/404: Задача не найдена
		writeJson(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	// 200: Задача успешно отдана
	writeJson(w, task, http.StatusOK)
}

// NextDateHandler — обработчик для расчета даты
func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(nextdate.DateFormat, nowStr)
		if err != nil {
			http.Error(w, "invalid now date", http.StatusBadRequest)
			return
		}
	}

	res, err := nextdate.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(res))
}
