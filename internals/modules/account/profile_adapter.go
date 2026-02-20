package account

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type profileAdapter struct {
	db *gorm.DB
}

type profileModel struct {
	UserID            uuid.UUID `gorm:"column:user_id"`
	FullName          string    `gorm:"column:full_name"`
	ProofOfAddressURL string    `gorm:"column:proof_of_address_url"`
	IDCardURL         string    `gorm:"column:id_card_url"`
}

func (profileModel) TableName() string {
	return "profiles"
}

func NewProfileAdapter(db *gorm.DB) ProfileRepository {
	return &profileAdapter{db}
}

func (p *profileAdapter) FindByUserID(tx *gorm.DB, userID uuid.UUID) (ProfileInfo, error) {
	var profile profileModel
	err := tx.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ProfileInfo{}, errors.New("profile not found")
		}
		return ProfileInfo{}, err
	}

	return ProfileInfo{
		FullName:          profile.FullName,
		ProofOfAddressURL: profile.ProofOfAddressURL,
		IDCardURL:         profile.IDCardURL,
	}, nil
}
