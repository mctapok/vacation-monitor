package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"vacation-monitor/config"
	"vacation-monitor/database"
	"vacation-monitor/handlers"
	"vacation-monitor/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Ошибка загрузки конфигурации:", err)
	}

	db, err := database.Init(cfg.DBPath)
	if err != nil {
		log.Fatal("Ошибка инициализации БД:", err)
	}
	defer db.Close()

	emailService := services.NewEmailService(cfg)
	scheduler := services.NewScheduler(db, emailService, cfg)
	scheduler.Start()

	h := handlers.New(db, emailService)

	http.HandleFunc("/", h.Home)

	http.HandleFunc("/employees", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/employees" {
			http.NotFound(w, r)
			return
		}

		switch r.Method {
		case "GET":
			h.EmployeesList(w, r)
		case "POST":
			h.EmployeeCreate(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/employees/search", func(w http.ResponseWriter, r *http.Request) {
		h.EmployeeSearch(w, r)
	})

	http.HandleFunc("/employees/new", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/employees/new" {
			http.NotFound(w, r)
			return
		}
		if r.Method == "GET" {
			h.EmployeeCreate(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/employees/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if strings.HasSuffix(path, "/edit") {
			switch r.Method {
			case "GET":
				h.EmployeeEdit(w, r)
			case "POST":
				h.EmployeeUpdate(w, r)
			default:
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		} else if strings.HasSuffix(path, "/delete") {
			if r.Method == "DELETE" {
				h.EmployeeDelete(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		} else {
			http.NotFound(w, r)
		}
	})

	http.HandleFunc("/vacations", h.VacationsList)
	http.HandleFunc("/vacations/new", h.VacationCreate)
	http.HandleFunc("/calendar", h.Calendar)

	http.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Сервер запущен на http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
