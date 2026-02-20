package profile

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VerificationTier string

const (
	Tier0 VerificationTier = "tier0" // No profile or empty profile
	Tier1 VerificationTier = "tier1" // Has profile (name, address) but no BVN/NIN
	Tier2 VerificationTier = "tier2" // Has BVN and NIN
	Tier3 VerificationTier = "tier3" // Has proof of address + ID card
)

type Profile struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	FullName  string    `gorm:"size:255"`
	Address   string    `gorm:"size:500"`
	
	// Encrypted fields
	NINNumber string `gorm:"size:255"` // Encrypted
	BVN       string `gorm:"size:255"` // Encrypted
	
	// Document URLs
	ProofOfAddressURL string `gorm:"size:500"`
	IDCardURL         string `gorm:"size:500"`
	
	// Verification tier
	Tier VerificationTier `gorm:"type:varchar(20);default:'tier0'"`
	
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index"`
}

func (p *Profile) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (Profile) TableName() string {
	return "profiles"
}
