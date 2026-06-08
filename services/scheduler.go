package services

import (
	"database/sql"
	"fmt"
	"log"
	"vacation-monitor/config"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	db           *sql.DB
	emailService *EmailService
	config       *config.Config
	cron         *cron.Cron
}

func NewScheduler(db *sql.DB, emailService *EmailService, cfg *config.Config) *Scheduler {
	return &Scheduler{
		db:           db,
		emailService: emailService,
		config:       cfg,
		cron:         cron.New(),
	}
}

func (s *Scheduler) Start() {
	// Пока просто логируем, без реальной отправки
	_, err := s.cron.AddFunc("0 9 1 * *", func() {
		log.Println("Отправка ежемесячных уведомлений...")
		s.sendMonthlyNotifications()
	})

	if err != nil {
		log.Printf("Ошибка настройки планировщика: %v", err)
		return
	}

	s.cron.Start()
	log.Println("Планировщик запущен")
}

func (s *Scheduler) sendMonthlyNotifications() {
	// Заглушка
	fmt.Println("Отправлены уведомления об отпусках на текущий месяц")
}
