package auth

import (
	"fmt"
	"goApp/internals/email"
)

type EmailService interface {
	SendVerificationEmail(to, token, baseURL string) error
}

type emailService struct {
	emailSvc email.Service
}

func NewEmailService(emailSvc email.Service) EmailService {
	return &emailService{
		emailSvc: emailSvc,
	}
}

func (e *emailService) SendVerificationEmail(to, token, baseURL string) error {
	subject := "Verify Your Email"
	verificationLink := fmt.Sprintf("%s/auth/verify-email?token=%s", baseURL, token)
	body := fmt.Sprintf("Click the link to verify your email:\n\n%s\n\nThis link will expire in 24 hours.", verificationLink)
	return e.emailSvc.SendEmail(to, subject, body)
}
