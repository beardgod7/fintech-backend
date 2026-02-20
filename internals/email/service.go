package email

import (
	"fmt"
	"net/smtp"
)

type Service interface {
	SendEmail(to, subject, body string) error
}

type service struct {
	smtpHost string
	smtpPort string
	from     string
	password string
}

func NewService(smtpHost, smtpPort, from, password string) Service {
	return &service{
		smtpHost: smtpHost,
		smtpPort: smtpPort,
		from:     from,
		password: password,
	}
}

func (e *service) SendEmail(to, subject, body string) error {
	message := []byte(fmt.Sprintf("Subject: %s\r\n\r\n%s", subject, body))

	auth := smtp.PlainAuth("", e.from, e.password, e.smtpHost)
	addr := fmt.Sprintf("%s:%s", e.smtpHost, e.smtpPort)

	return smtp.SendMail(addr, auth, e.from, []string{to}, message)
}
