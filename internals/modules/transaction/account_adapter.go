package transaction

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type accountAdapter struct {
	db *gorm.DB
}

type accountModel struct {
	ID            uuid.UUID `gorm:"column:id"`
	UserID        uuid.UUID `gorm:"column:user_id"`
	AccountNumber string    `gorm:"column:account_number"`
	Balance       float64   `gorm:"column:balance"`
}

func (accountModel) TableName() string {
	return "accounts"
}

func NewAccountAdapter(db *gorm.DB) AccountRepository {
	return &accountAdapter{db}
}

func (a *accountAdapter) FindByID(tx *gorm.DB, id uuid.UUID) (*Account, error) {
	var acc accountModel
	err := tx.Where("id = ?", id).First(&acc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, err
	}

	return &Account{
		ID:            acc.ID,
		UserID:        acc.UserID,
		AccountNumber: acc.AccountNumber,
		Balance:       acc.Balance,
	}, nil
}

func (a *accountAdapter) FindByAccountNumber(tx *gorm.DB, accountNumber string) (*Account, error) {
	var acc accountModel
	err := tx.Where("account_number = ?", accountNumber).First(&acc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // Return nil without error for not found
		}
		return nil, err
	}

	return &Account{
		ID:            acc.ID,
		UserID:        acc.UserID,
		AccountNumber: acc.AccountNumber,
		Balance:       acc.Balance,
	}, nil
}

func (a *accountAdapter) UpdateBalance(tx *gorm.DB, accountID uuid.UUID, newBalance float64) error {
	return tx.Model(&accountModel{}).Where("id = ?", accountID).Update("balance", newBalance).Error
}
