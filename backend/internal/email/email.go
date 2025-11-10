package email

import (
	"fmt"
	"log"
	"net/smtp"
)

// Config holds email server credentials
type Config struct {
	Host string
	Port string
	User string
	Pass string
	From string
}

// SendEmail sends a simple email
func SendEmail(cfg Config, to, subject, body string) error {
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	auth := smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)

	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s\r\n", to, subject, body))

	err := smtp.SendMail(addr, auth, cfg.From, []string{to}, msg)
	if err != nil {
		log.Printf("[Email] Failed to send email to %s: %v", to, err)
		return err
	}

	log.Printf("[Email] Sent email to %s", to)
	return nil
}
