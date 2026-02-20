package auth

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Service interface {
	Register(req RegisterRequest) (*RegisterResponse, error)
	Login(req LoginRequest) (*LoginResponse, error)
	VerifyEmail(req VerifyEmailRequest) (*VerifyEmailResponse, error)
}

type service struct {
	db           *gorm.DB
	repo         Repository
	emailService EmailService
	jwtSecret    string
	baseURL      string
}

func NewService(db *gorm.DB, repo Repository, emailService EmailService, jwtSecret, baseURL string) Service {
	return &service{db, repo, emailService, jwtSecret, baseURL}
}

func normalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func (s *service) Register(req RegisterRequest) (*RegisterResponse, error) {

	req.Email = normalizeEmail(req.Email)
	req.Username = strings.TrimSpace(req.Username)

	if err := ValidatePassword(req.Password); err != nil {
		return nil, err
	}

	returnValue := &RegisterResponse{}

	err := s.db.Transaction(func(tx *gorm.DB) error {

		hashedPassword, err := HashPassword(req.Password)
		if err != nil {
			return err
		}

		user := &NewUser{
			Email:    req.Email,
			Username: req.Username,
			Password: hashedPassword,
		}

		if err := s.repo.Create(tx, user); err != nil {
			return err
		}

		token, err := GenerateVerificationToken()
		if err != nil {
			return err
		}

		verificationToken := &VerificationToken{
			UserID:    user.ID,
			Token:     token,
			TokenType: "email_verification",
			ExpiresAt: time.Now().Add(24 * time.Hour),
		}

		if err := s.repo.CreateVerificationToken(tx, verificationToken); err != nil {
			return err
		}

		if err := s.emailService.SendVerificationEmail(user.Email, token, s.baseURL); err != nil {
			return err
		}

		returnValue.ID = user.ID
		returnValue.Email = user.Email
		returnValue.Username = user.Username

		return nil
	})

	if err != nil {
		return nil, err
	}

	return returnValue, nil
}

func (s *service) Login(req LoginRequest) (*LoginResponse, error) {
	req.Login = strings.TrimSpace(strings.ToLower(req.Login))

	var user *NewUser
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		user, err = s.repo.FindByEmailOrUsername(tx, req.Login)
		if err != nil {
			return err
		}

		if err := CheckPassword(user.Password, req.Password); err != nil {
			return errors.New("invalid credentials")
		}

		// If user is not verified, resend verification email
		if !user.IsEmailVerified {
			token, err := GenerateVerificationToken()
			if err != nil {
				return err
			}

			verificationToken := &VerificationToken{
				UserID:    user.ID,
				Token:     token,
				TokenType: "email_verification",
				ExpiresAt: time.Now().Add(24 * time.Hour),
			}

			if err := s.repo.CreateVerificationToken(tx, verificationToken); err != nil {
				return err
			}

			if err := s.emailService.SendVerificationEmail(user.Email, token, s.baseURL); err != nil {
				return err
			}

			return errors.New("email not verified. verification link has been resent to your email")
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	token, err := GenerateJWT(user.ID, user.Email, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token: token,
		User: UserInfo{
			ID:              user.ID,
			Username:        user.Username,
			Email:           user.Email,
			IsEmailVerified: user.IsEmailVerified,
		},
	}, nil
}

func (s *service) VerifyEmail(req VerifyEmailRequest) (*VerifyEmailResponse, error) {
	err := s.db.Transaction(func(tx *gorm.DB) error {
		verificationToken, err := s.repo.FindByVerificationToken(tx, req.Token)
		if err != nil {
			return err
		}

		if time.Now().After(verificationToken.ExpiresAt) {
			return errors.New("token expired")
		}

		user := &verificationToken.User
		user.IsEmailVerified = true

		if err := s.repo.Update(tx, user); err != nil {
			return err
		}

		return s.repo.MarkTokenAsUsed(tx, verificationToken.ID)
	})

	if err != nil {
		return nil, err
	}

	return &VerifyEmailResponse{Message: "Email verified successfully"}, nil
}
