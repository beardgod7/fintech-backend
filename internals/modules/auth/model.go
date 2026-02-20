package auth

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NewUser struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email           string     `gorm:"uniqueIndex;size:255;not null"`
	Username        string     `gorm:"uniqueIndex;size:100;not null"`
	Password        string     `gorm:"not null"`
	IsEmailVerified bool       `gorm:"default:false"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time `gorm:"index"`
}

type VerificationToken struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	Token     string     `gorm:"size:255;not null;uniqueIndex"`
	TokenType string     `gorm:"size:50;not null"` // email_verification, password_reset
	ExpiresAt time.Time  `gorm:"not null"`
	UsedAt    *time.Time
	CreatedAt time.Time
	User      NewUser `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

func (u *NewUser) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (v *VerificationToken) BeforeCreate(tx *gorm.DB) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	return nil
}

func (NewUser) TableName() string {
	return "new_users"
}

func (VerificationToken) TableName() string {
	return "verification_tokens"
}
