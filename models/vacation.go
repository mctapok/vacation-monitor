package models

import "time"

type Vacation struct {
    ID         int       `json:"id"`
    EmployeeID int       `json:"employee_id"`
    StartDate  string    `json:"start_date"`
    EndDate    string    `json:"end_date"`
    Type       string    `json:"type"`
    Status     string    `json:"status"`
    CreatedAt  time.Time `json:"created_at"`
    EmployeeName string  `json:"employee_name,omitempty"`
}

type VacationCalendar struct {
    Month     string
    Year      int
    Vacations []Vacation
}