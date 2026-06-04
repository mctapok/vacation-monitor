package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    ServerPort       string
    DBPath           string
    SMTPHost         string
    SMTPPort         string
    SMTPUser         string
    SMTPPass         string
    FromEmail        string
    AdminEmail       string
    NotificationDay  string
    NotificationHour string
}

func Load() (*Config, error) {
    // Загружаем .env файл (если есть)
    godotenv.Load()

    return &Config{
        ServerPort:       getEnv("SERVER_PORT", "8080"),
        DBPath:           getEnv("DB_PATH", "./data/vacation.db"),
        SMTPHost:         getEnv("SMTP_HOST", "smtp.gmail.com"),
        SMTPPort:         getEnv("SMTP_PORT", "587"),
        SMTPUser:         getEnv("SMTP_USER", ""),
        SMTPPass:         getEnv("SMTP_PASS", ""),
        FromEmail:        getEnv("FROM_EMAIL", ""),
        AdminEmail:       getEnv("ADMIN_EMAIL", ""),
        NotificationDay:  getEnv("NOTIFICATION_DAY", "1"),
        NotificationHour: getEnv("NOTIFICATION_HOUR", "9"),
    }, nil
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}