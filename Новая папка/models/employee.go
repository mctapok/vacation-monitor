package models

import "time"

type Employee struct {
    ID         int       `json:"id"`
    Name       string    `json:"name"`
    Email      string    `json:"email"`
    Department string    `json:"department"`
    Position   string    `json:"position"`
    CreatedAt  time.Time `json:"created_at"`
}