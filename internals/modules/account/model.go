package account

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountType string

const (
	Savings     AccountType = "savings"
	Current     AccountType = "current"
	Domiciliary AccountType = "domiciliary"
)

type Account struct {
	ID            uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID        uuid.UUID   `gorm:"type:uuid;not null;index:idx_user_account_type"`
	AccountNumber string      `gorm:"size:10;uniqueIndex;not null"`
	AccountType   AccountType `gorm:"type:varchar(20);not null;index:idx_user_account_type"`
	Balance       float64     `gorm:"type:decimal(15,2);default:0"`
	Currency      string      `gorm:"size:3;default:'NGN'"`
	IsActive      bool        `gorm:"default:true"`
	Version       int         `gorm:"default:0;not null"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time `gorm:"index"`
}

func (a *Account) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (Account) TableName() string {
	return "accounts"
}

// Add unique constraint on user_id and account_type
func (Account) Indexes() []gorm.Index {
	return []gorm.Index{
		{
			Name:    "idx_user_account_type",
			Fields:  []string{"user_id", "account_type"},
			Unique:  true,
			Comment: "Prevent duplicate account types per user",
		},
	}
}
