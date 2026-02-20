package account

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	Create(tx *gorm.DB, account *Account) error
	FindByUserID(tx *gorm.DB, userID uuid.UUID) ([]Account, error)
	FindByAccountNumber(tx *gorm.DB, accountNumber string) (*Account, error)
	AccountNumberExists(tx *gorm.DB, accountNumber string) (bool, error)
	UserHasAccountType(tx *gorm.DB, userID uuid.UUID, accountType AccountType) (bool, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(tx *gorm.DB, account *Account) error {
	err := tx.Create(account).Error
	if err != nil {
		return parseDBError(err)
	}
	return nil
}

func parseDBError(err error) error {
	if err == nil {
		return nil
	}
	
	// Check for unique constraint violation
	errMsg := err.Error()
	if contains(errMsg, "duplicate") || contains(errMsg, "unique") || contains(errMsg, "idx_user_account_type") {
		return errors.New("you already have an account of this type")
	}
	
	return err
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && 
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		containsSubstring(s, substr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func (r *repository) FindByUserID(tx *gorm.DB, userID uuid.UUID) ([]Account, error) {
	var accounts []Account
	err := tx.Where("user_id = ?", userID).Find(&accounts).Error
	return accounts, err
}

func (r *repository) FindByAccountNumber(tx *gorm.DB, accountNumber string) (*Account, error) {
	var account Account
	err := tx.Where("account_number = ?", accountNumber).First(&account).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("account not found")
		}
		return nil, err
	}
	return &account, nil
}

func (r *repository) AccountNumberExists(tx *gorm.DB, accountNumber string) (bool, error) {
	var count int64
	err := tx.Model(&Account{}).Where("account_number = ?", accountNumber).Count(&count).Error
	return count > 0, err
}

func (r *repository) UserHasAccountType(tx *gorm.DB, userID uuid.UUID, accountType AccountType) (bool, error) {
	var count int64
	// Use SELECT FOR UPDATE to lock the rows during check
	err := tx.Model(&Account{}).
		Where("user_id = ? AND account_type = ?", userID, accountType).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Count(&count).Error
	return count > 0, err
}
