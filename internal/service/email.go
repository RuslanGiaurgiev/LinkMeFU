package service

import (
	"fmt"
	"log"
)

type EmailService struct {
	// В реальном приложении здесь будут настройки SMTP
	// Для MVP просто логируем отправку
}

func NewEmailService() *EmailService {
	return &EmailService{}
}

func (s *EmailService) SendMagicLink(email, token string) error {
	// В реальном приложении здесь будет отправка email через SMTP
	// Для MVP просто выводим ссылку в лог
	magicLink := fmt.Sprintf("http://localhost:8080/auth/callback?token=%s", token)

	log.Printf("=== MAGIC LINK EMAIL ===")
	log.Printf("To: %s", email)
	log.Printf("Subject: Your LinkMeFu Login Link")
	log.Printf("Message: Click the link to login: %s", magicLink)
	log.Printf("=== END EMAIL ===")

	// Здесь можно интегрировать с SendGrid, Mailgun, или другим email-сервисом
	// Пример для SendGrid:
	/*
		from := email.NewEmail("LinkMeFu", "noreply@linkmefu.com")
		to := email.NewEmail("User", email)
		subject := "Your LinkMeFu Login Link"
		content := fmt.Sprintf("Click here to login: %s", magicLink)
		message := email.NewSingleEmail(from, subject, to, content, content)

		client := sendgrid.NewSendClient(s.sendgridKey)
		response, err := client.Send(message)
		if err != nil {
			return err
		}
		if response.StatusCode >= 400 {
			return fmt.Errorf("email sending failed with status: %d", response.StatusCode)
		}
	*/

	return nil
}

func (s *EmailService) SendNotification(email, subject, message string) error {
	log.Printf("=== NOTIFICATION EMAIL ===")
	log.Printf("To: %s", email)
	log.Printf("Subject: %s", subject)
	log.Printf("Message: %s", message)
	log.Printf("=== END EMAIL ===")
	return nil
}
