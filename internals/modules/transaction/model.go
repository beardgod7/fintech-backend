package transaction

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransactionType string
type TransactionStatus string

const (
	TypeDeposit  TransactionType = "deposit"
	TypeWithdraw TransactionType = "withdraw"
	TypeTransfer TransactionType = "transfer"
)

const (
	StatusPending   TransactionStatus = "pending"
	StatusCompleted TransactionStatus = "completed"
	StatusFailed    TransactionStatus = "failed"
)

type Transaction struct {
	ID              uuid.UUID         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	IdempotencyKey  string            `gorm:"size:255;uniqueIndex;not null"`
	UserID          uuid.UUID         `gorm:"type:uuid;not null;index"`
	AccountID       uuid.UUID         `gorm:"type:uuid;not null;index"`
	Type            TransactionType   `gorm:"type:varchar(20);not null"`
	Amount          float64           `gorm:"type:decimal(15,2);not null"`
	BalanceBefore   float64           `gorm:"type:decimal(15,2);not null"`
	BalanceAfter    float64           `gorm:"type:decimal(15,2);not null"`
	Status          TransactionStatus `gorm:"type:varchar(20);not null;default:'pending'"`
	Reference       string            `gorm:"size:100;uniqueIndex;not null"`
	Narration       string            `gorm:"size:500"`
	
	// For transfers
	RecipientName          string `gorm:"size:255"`
	RecipientAccountNumber string `gorm:"size:20"`
	RecipientBank          string `gorm:"size:100"`
	
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.Reference == "" {
		t.Reference = generateReference()
	}
	return nil
}

func (Transaction) TableName() string {
	return "transactions"
}

func generateReference() string {
	return fmt.Sprintf("TXN%d%s", time.Now().Unix(), uuid.New().String()[:8])
}
