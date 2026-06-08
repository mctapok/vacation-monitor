package services

import (
	"fmt"
	//"net/smtp"
	"vacation-monitor/config"
)

type EmailService struct {
	config *config.Config
}

func NewEmailService(cfg *config.Config) *EmailService {
	return &EmailService{config: cfg}
}

func (s *EmailService) SendVacationNotification(to string, subject string, body string) error {
	// Заглушка на время разработки
	fmt.Printf("Email to: %s, subject: %s\n", to, subject)
	fmt.Printf("Body: %s\n", body)
	return nil

	// Раскомментировать когда будет готов SMTP
	/*
		auth := smtp.PlainAuth("",
			s.config.SMTPUser,
			s.config.SMTPPass,
			s.config.SMTPHost,
		)

		msg := []byte(fmt.Sprintf(
			"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"\r\n"+
			"%s",
			s.config.FromEmail, to, subject, body,
		))

		addr := fmt.Sprintf("%s:%s", s.config.SMTPHost, s.config.SMTPPort)
		return smtp.SendMail(addr, auth, s.config.FromEmail, []string{to}, msg)
	*/
}
