package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"vacation-monitor/models"
	"vacation-monitor/services"
)

type Handler struct {
	db           *sql.DB
	emailService *services.EmailService
	tmpl         *template.Template
}

func New(db *sql.DB, emailService *services.EmailService) *Handler {
	tmpl := template.Must(template.ParseFiles(
		"templates/base.html",
		"templates/home.html",
		"templates/employees/list.html",
		"templates/employees/form.html",
	))

	return &Handler{
		db:           db,
		emailService: emailService,
		tmpl:         tmpl,
	}
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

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
		"Template":        "home",
		"EmployeeCount":   employeeCount,
		"ActiveVacations": activeVacations,
		"MonthVacations":  monthVacations,
	}

	err := h.tmpl.ExecuteTemplate(w, "base.html", data)
	if err != nil {
		log.Printf("Ошибка рендеринга home: %v", err)
	}
}

func (h *Handler) EmployeesList(w http.ResponseWriter, r *http.Request) {
	employees, err := h.getAllEmployees()
	if err != nil {
		http.Error(w, "Ошибка получения сотрудников", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Template":  "employees",
		"Employees": employees,
	}

	err = h.tmpl.ExecuteTemplate(w, "base.html", data)
	if err != nil {
		log.Printf("Ошибка рендеринга списка: %v", err)
	}
}

func (h *Handler) EmployeeCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		h.tmpl.ExecuteTemplate(w, "employee-form", nil)
		return
	}

	if r.Method == "POST" {
		name := r.FormValue("name")
		email := r.FormValue("email")
		department := r.FormValue("department")
		position := r.FormValue("position")

		log.Printf("Создание сотрудника: %s, %s, %s, %s", name, email, department, position)

		if name == "" || email == "" {
			http.Error(w, "Имя и email обязательны", http.StatusBadRequest)
			return
		}

		_, err := h.db.Exec(
			"INSERT INTO employees (name, email, department, position) VALUES (?, ?, ?, ?)",
			name, email, department, position,
		)
		if err != nil {
			log.Printf("Ошибка создания: %v", err)
			if strings.Contains(err.Error(), "UNIQUE") {
				http.Error(w, "Сотрудник с таким email уже существует", http.StatusConflict)
				return
			}
			http.Error(w, "Ошибка создания сотрудника", http.StatusInternalServerError)
			return
		}

		log.Println("Сотрудник создан успешно")

		employees, _ := h.getAllEmployees()
		h.tmpl.ExecuteTemplate(w, "employees-table", map[string]interface{}{
			"Employees": employees,
		})
	}
}

func (h *Handler) EmployeeEdit(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/employees/")
	idStr = strings.TrimSuffix(idStr, "/edit")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	var emp models.Employee
	err = h.db.QueryRow(
		"SELECT id, name, email, department, position FROM employees WHERE id = ?",
		id,
	).Scan(&emp.ID, &emp.Name, &emp.Email, &emp.Department, &emp.Position)

	if err != nil {
		http.Error(w, "Сотрудник не найден", http.StatusNotFound)
		return
	}

	h.tmpl.ExecuteTemplate(w, "employee-form", map[string]interface{}{
		"Employee": emp,
	})
}

func (h *Handler) EmployeeUpdate(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/employees/")
	idStr = strings.TrimSuffix(idStr, "/edit")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")
	department := r.FormValue("department")
	position := r.FormValue("position")

	_, err = h.db.Exec(
		"UPDATE employees SET name=?, email=?, department=?, position=? WHERE id=?",
		name, email, department, position, id,
	)
	if err != nil {
		http.Error(w, "Ошибка обновления", http.StatusInternalServerError)
		return
	}

	// Возвращаем обновленную таблицу
	employees, _ := h.getAllEmployees()
	h.tmpl.ExecuteTemplate(w, "employees-table", map[string]interface{}{
		"Employees": employees,
	})
}

func (h *Handler) EmployeeDelete(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/employees/")
	idStr = strings.TrimSuffix(idStr, "/delete")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	_, err = h.db.Exec("DELETE FROM employees WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	// Возвращаем обновленную таблицу
	employees, _ := h.getAllEmployees()
	h.tmpl.ExecuteTemplate(w, "employees-table", map[string]interface{}{
		"Employees": employees,
	})
}

func (h *Handler) EmployeeSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("search")

	rows, err := h.db.Query(
		"SELECT id, name, email, department, position FROM employees WHERE name LIKE ? OR email LIKE ? OR department LIKE ? ORDER BY name",
		"%"+query+"%", "%"+query+"%", "%"+query+"%",
	)
	if err != nil {
		http.Error(w, "Ошибка поиска", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		rows.Scan(&emp.ID, &emp.Name, &emp.Email, &emp.Department, &emp.Position)
		employees = append(employees, emp)
	}

	h.tmpl.ExecuteTemplate(w, "employees-table", map[string]interface{}{
		"Employees": employees,
	})
}

func (h *Handler) getAllEmployees() ([]models.Employee, error) {
	rows, err := h.db.Query("SELECT id, name, email, department, position FROM employees ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		rows.Scan(&emp.ID, &emp.Name, &emp.Email, &emp.Department, &emp.Position)
		employees = append(employees, emp)
	}
	return employees, nil
}

func (h *Handler) VacationsList(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Список отпусков (в разработке)")
}

func (h *Handler) VacationCreate(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Создание отпуска (в разработке)")
}

func (h *Handler) Calendar(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Календарь отпусков (в разработке)")
}
