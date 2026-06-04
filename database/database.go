package database

import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

func Init(dbPath string) (*sql.DB, error) {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, err
    }

    // Включаем поддержку внешних ключей
    _, err = db.Exec("PRAGMA foreign_keys = ON")
    if err != nil {
        return nil, err
    }

    // Создаем таблицы
    if err := migrate(db); err != nil {
        return nil, err
    }

    return db, nil
}

func migrate(db *sql.DB) error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS employees (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            email TEXT NOT NULL UNIQUE,
            department TEXT,
            position TEXT,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )`,
        
        `CREATE TABLE IF NOT EXISTS vacations (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            employee_id INTEGER NOT NULL,
            start_date DATE NOT NULL,
            end_date DATE NOT NULL,
            type TEXT DEFAULT 'paid',
            status TEXT DEFAULT 'approved',
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (employee_id) REFERENCES employees(id) ON DELETE CASCADE
        )`,
        
        `CREATE TABLE IF NOT EXISTS notification_logs (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            sent_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            month INTEGER NOT NULL,
            year INTEGER NOT NULL,
            recipients_count INTEGER,
            vacations_count INTEGER
        )`,
        
        `CREATE INDEX IF NOT EXISTS idx_vacations_dates 
         ON vacations(start_date, end_date)`,
        
        `CREATE INDEX IF NOT EXISTS idx_vacations_employee 
         ON vacations(employee_id)`,
    }

    for _, query := range queries {
        if _, err := db.Exec(query); err != nil {
            return err
        }
    }

    return nil
}