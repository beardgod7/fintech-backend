package auth

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgconn"
	"gorm.io/gorm"
)

type Repository interface {
	Create(tx *gorm.DB, user *NewUser) error
	FindByEmail(tx *gorm.DB, email string) (*NewUser, error)
	FindByUsername(tx *gorm.DB, username string) (*NewUser, error)
	FindByEmailOrUsername(tx *gorm.DB, login string) (*NewUser, error)
	FindByVerificationToken(tx *gorm.DB, token string) (*VerificationToken, error)
	Update(tx *gorm.DB, user *NewUser) error
	CreateVerificationToken(tx *gorm.DB, token *VerificationToken) error
	MarkTokenAsUsed(tx *gorm.DB, tokenID uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(tx *gorm.DB, user *NewUser) error {
	err := tx.Create(user).Error
	if err != nil {
		return parseDBError(err)
	}
	return nil
}

func parseDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return errors.New("email already exists")
		}
	}
	return err
}

func (r *repository) FindByEmail(tx *gorm.DB, email string) (*NewUser, error) {
	var user NewUser
	err := tx.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *repository) FindByVerificationToken(tx *gorm.DB, token string) (*VerificationToken, error) {
	var verificationToken VerificationToken
	err := tx.Preload("User").Where("token = ? AND used_at IS NULL", token).First(&verificationToken).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid or used token")
		}
		return nil, err
	}
	return &verificationToken, nil
}

func (r *repository) Update(tx *gorm.DB, user *NewUser) error {
	return tx.Save(user).Error
}

func (r *repository) CreateVerificationToken(tx *gorm.DB, token *VerificationToken) error {
	return tx.Create(token).Error
}

func (r *repository) MarkTokenAsUsed(tx *gorm.DB, tokenID uuid.UUID) error {
	now := time.Now()
	return tx.Model(&VerificationToken{}).Where("id = ?", tokenID).Update("used_at", now).Error
}

func (r *repository) FindByUsername(tx *gorm.DB, username string) (*NewUser, error) {
	var user NewUser
	err := tx.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *repository) FindByEmailOrUsername(tx *gorm.DB, login string) (*NewUser, error) {
	var user NewUser
	err := tx.Where("email = ? OR username = ?", login, login).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}
