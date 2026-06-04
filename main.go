package main

import (
    "fmt"
    "log"
    "net/http"
    "vacation-monitor/config"
    "vacation-monitor/database"
    "vacation-monitor/handlers"
    "vacation-monitor/services"
)

func main() {
    // Загрузка конфигурации
    cfg, err := config.Load()
    if err != nil {
        log.Fatal("Ошибка загрузки конфигурации:", err)
    }

    // Инициализация БД
    db, err := database.Init(cfg.DBPath)
    if err != nil {
        log.Fatal("Ошибка инициализации БД:", err)
    }
    defer db.Close()

    // Сервисы
    emailService := services.NewEmailService(cfg)
    scheduler := services.NewScheduler(db, emailService, cfg)
    scheduler.Start()

    // Обработчики
    h := handlers.New(db, emailService)

    // Маршруты
    http.HandleFunc("/", h.Home)
    http.HandleFunc("/employees", h.EmployeesList)
    http.HandleFunc("/employees/new", h.EmployeeCreate)
    http.HandleFunc("/employees/delete", h.EmployeeDelete)
    http.HandleFunc("/vacations", h.VacationsList)
    http.HandleFunc("/vacations/new", h.VacationCreate)
    http.HandleFunc("/calendar", h.Calendar)
    
    // Статические файлы
    http.Handle("/static/", http.StripPrefix("/static/", 
        http.FileServer(http.Dir("static"))))

    // Запуск сервера
    addr := fmt.Sprintf(":%s", cfg.ServerPort)
    log.Printf("Сервер запущен на http://localhost%s", addr)
    log.Fatal(http.ListenAndServe(addr, nil))
}