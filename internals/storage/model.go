package storage

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Upload struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index"`
	FileName     string    `gorm:"size:255;not null"`
	FileType     string    `gorm:"size:50;not null"` // image/jpeg, image/png, application/pdf
	FileSize     int64     `gorm:"not null"`
	FileData     []byte    `gorm:"type:bytea;not null"`
	DocumentType string    `gorm:"size:50"` // proof_of_address, id_card
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *Upload) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (Upload) TableName() string {
	return "uploads"
}
