package profile

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	Create(tx *gorm.DB, profile *Profile) error
	FindByUserID(tx *gorm.DB, userID uuid.UUID) (*Profile, error)
	Update(tx *gorm.DB, profile *Profile) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(tx *gorm.DB, profile *Profile) error {
	return tx.Create(profile).Error
}

func (r *repository) FindByUserID(tx *gorm.DB, userID uuid.UUID) (*Profile, error) {
	var profile Profile
	err := tx.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("profile not found")
		}
		return nil, err
	}
	return &profile, nil
}

func (r *repository) Update(tx *gorm.DB, profile *Profile) error {
	return tx.Save(profile).Error
}
