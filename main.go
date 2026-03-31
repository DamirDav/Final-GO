package main

import (
	"Final-GO/pkg/api"
	"Final-GO/pkg/db"
	"log"
	"net/http"
	"os"
)

func main() {
	// 1. Инициализация базы данных
	err := db.Init()
	if err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer db.DB.Close()

	// 2. Регистрация обработчиков (Маршруты)

	// Расчет даты
	http.HandleFunc("/api/nextdate", api.NextDateHandler)

	//  Работа с задачей (POST, GET, PUT, DELETE)
	http.HandleFunc("/api/task", api.TaskHandler)

	//  Получение списка всех задач
	http.HandleFunc("/api/tasks", api.GetTasksHandler)

	//  Отметка о выполнении задачи
	http.HandleFunc("/api/task/done", api.TaskDoneHandler)

	//  Настройка раздачи статических файлов фронтенда
	http.Handle("/", http.FileServer(http.Dir("./web")))

	// 3. Настройка порта
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	log.Printf("Сервер запущен на http://localhost:%s", port)

	// 4. Запуск сервера
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
