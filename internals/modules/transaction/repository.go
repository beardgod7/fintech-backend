package transaction

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	Create(tx *gorm.DB, transaction *Transaction) error
	FindByIdempotencyKey(tx *gorm.DB, key string) (*Transaction, error)
	FindByUserID(tx *gorm.DB, userID uuid.UUID, limit, offset int) ([]Transaction, int64, error)
	FindByAccountID(tx *gorm.DB, accountID uuid.UUID, limit, offset int) ([]Transaction, int64, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(tx *gorm.DB, transaction *Transaction) error {
	return tx.Create(transaction).Error
}

func (r *repository) FindByIdempotencyKey(tx *gorm.DB, key string) (*Transaction, error) {
	var transaction Transaction
	err := tx.Where("idempotency_key = ?", key).First(&transaction).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &transaction, nil
}

func (r *repository) FindByUserID(tx *gorm.DB, userID uuid.UUID, limit, offset int) ([]Transaction, int64, error) {
	var transactions []Transaction
	var total int64

	if err := tx.Model(&Transaction{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := tx.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error

	return transactions, total, err
}

func (r *repository) FindByAccountID(tx *gorm.DB, accountID uuid.UUID, limit, offset int) ([]Transaction, int64, error) {
	var transactions []Transaction
	var total int64

	if err := tx.Model(&Transaction{}).Where("account_id = ?", accountID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := tx.Where("account_id = ?", accountID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error

	return transactions, total, err
}
