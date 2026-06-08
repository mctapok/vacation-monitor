package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"time"
	"vacation-monitor/services"
)

type Handler struct {
	db           *sql.DB
	emailService *services.EmailService
	tmpl         *template.Template
}

func New(db *sql.DB, emailService *services.EmailService) *Handler {
	tmpl := template.Must(template.New("base").ParseFiles(
		"templates/base.html",
		"templates/home.html",
	))

	return &Handler{
		db:           db,
		emailService: emailService,
		tmpl:         tmpl,
	}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	var employeeCount, activeVacations, monthVacations int

	h.db.QueryRow("SELECT COUNT(*) FROM employees").Scan(&employeeCount)

	today := time.Now().Format("2006-01-02")
	h.db.QueryRow(
		"SELECT COUNT(*) FROM vacations WHERE ? BETWEEN start_date AND end_date",
		today).Scan(&activeVacations)

	currentMonth := time.Now().Format("2006-01")
	h.db.QueryRow(
		"SELECT COUNT(*) FROM vacations WHERE strftime('%Y-%m', start_date) = ?",
		currentMonth).Scan(&monthVacations)

	data := map[string]interface{}{
		"EmployeeCount":   employeeCount,
		"ActiveVacations": activeVacations,
		"MonthVacations":  monthVacations,
	}

	err := h.tmpl.ExecuteTemplate(w, "base.html", data)
	if err != nil {
		log.Printf("Ошибка рендеринга: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) EmployeesList(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Список сотрудников (в разработке)"))
}

func (h *Handler) EmployeeCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Создание сотрудника (в разработке)"))
}

func (h *Handler) EmployeeDelete(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Удаление сотрудника (в разработке)"))
}

func (h *Handler) VacationsList(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Список отпусков (в разработке)"))
}

func (h *Handler) VacationCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Создание отпуска (в разработке)"))
}

func (h *Handler) Calendar(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Календарь отпусков (в разработке)"))
}
