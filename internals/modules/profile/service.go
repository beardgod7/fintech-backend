package profile

import (
	"fmt"
	"mime/multipart"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	GetProfile(userID uuid.UUID) (*ProfileResponse, error)
	UpdateProfile(userID uuid.UUID, req UpdateProfileRequest) (*ProfileResponse, error)
	UploadDocument(userID uuid.UUID, documentType string, file *multipart.FileHeader) (string, error)
}

type service struct {
	db            *gorm.DB
	repo          Repository
	encryptionKey []byte
	storageSvc    StorageService
}

type StorageService interface {
	UploadFile(file *multipart.FileHeader, folder string, userID uuid.UUID, documentType string) (string, error)
	DeleteFile(uploadID string) error
	GetFile(uploadID string) (*StorageFile, error)
}

type StorageFile struct {
	ID       string
	FileName string
	FileType string
	FileSize int64
	FileData []byte
}

func NewService(db *gorm.DB, repo Repository, encryptionKey string, storageSvc StorageService) Service {
	// Ensure key is 32 bytes for AES-256
	key := []byte(encryptionKey)
	if len(key) < 32 {
		// Pad key to 32 bytes
		padded := make([]byte, 32)
		copy(padded, key)
		key = padded
	} else if len(key) > 32 {
		key = key[:32]
	}

	return &service{db, repo, key, storageSvc}
}

func (s *service) GetProfile(userID uuid.UUID) (*ProfileResponse, error) {
	var profile *Profile
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		profile, err = s.repo.FindByUserID(tx, userID)
		return err
	})

	if err != nil {
		return nil, err
	}

	return &ProfileResponse{
		ID:                profile.ID,
		UserID:            profile.UserID,
		FullName:          profile.FullName,
		Address:           profile.Address,
		HasNIN:            profile.NINNumber != "",
		HasBVN:            profile.BVN != "",
		ProofOfAddressURL: profile.ProofOfAddressURL,
		IDCardURL:         profile.IDCardURL,
		Tier:              profile.Tier,
	}, nil
}

func (s *service) UpdateProfile(userID uuid.UUID, req UpdateProfileRequest) (*ProfileResponse, error) {
	var profile *Profile
	
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		profile, err = s.repo.FindByUserID(tx, userID)
		
		// Create profile if doesn't exist
		if err != nil {
			profile = &Profile{
				UserID: userID,
			}
		}

		// Update basic fields
		if req.FullName != "" {
			profile.FullName = req.FullName
		}
		if req.Address != "" {
			profile.Address = req.Address
		}

		// Encrypt and update sensitive fields
		if req.NINNumber != "" {
			encrypted, err := Encrypt(req.NINNumber, s.encryptionKey)
			if err != nil {
				return err
			}
			profile.NINNumber = encrypted
		}
		if req.BVN != "" {
			encrypted, err := Encrypt(req.BVN, s.encryptionKey)
			if err != nil {
				return err
			}
			profile.BVN = encrypted
		}

		// Calculate tier
		profile.Tier = s.calculateTier(profile)

		// Save or update
		if profile.ID == uuid.Nil {
			return s.repo.Create(tx, profile)
		}
		return s.repo.Update(tx, profile)
	})

	if err != nil {
		return nil, err
	}

	return &ProfileResponse{
		ID:                profile.ID,
		UserID:            profile.UserID,
		FullName:          profile.FullName,
		Address:           profile.Address,
		HasNIN:            profile.NINNumber != "",
		HasBVN:            profile.BVN != "",
		ProofOfAddressURL: profile.ProofOfAddressURL,
		IDCardURL:         profile.IDCardURL,
		Tier:              profile.Tier,
	}, nil
}

func (s *service) calculateTier(profile *Profile) VerificationTier {
	hasProofOfAddress := profile.ProofOfAddressURL != ""
	hasNIN := profile.NINNumber != ""
	hasBVN := profile.BVN != ""
	hasIDCard := profile.IDCardURL != ""
	hasBasicInfo := profile.FullName != "" || profile.Address != ""

	// Tier 3: Has both proof of address AND ID card
	if hasProofOfAddress && hasIDCard {
		return Tier3
	}

	// Tier 2: Has BVN and NIN
	if hasNIN && hasBVN {
		return Tier2
	}

	// Tier 1: Has basic profile info (name/address) but no BVN/NIN
	if hasBasicInfo {
		return Tier1
	}

	// Tier 0: No profile or empty profile
	return Tier0
}


func (s *service) UploadDocument(userID uuid.UUID, documentType string, file *multipart.FileHeader) (string, error) {
	// Upload file to storage (database)
	folder := "documents"
	uploadID, err := s.storageSvc.UploadFile(file, folder, userID, documentType)
	if err != nil {
		return "", err
	}

	// Update profile with upload ID
	err = s.db.Transaction(func(tx *gorm.DB) error {
		profile, err := s.repo.FindByUserID(tx, userID)
		if err != nil {
			// Create profile if doesn't exist
			profile = &Profile{
				UserID: userID,
			}
		}

		// Update appropriate field with upload ID
		if documentType == "proof_of_address" {
			// Delete old file if exists
			if profile.ProofOfAddressURL != "" {
				s.storageSvc.DeleteFile(profile.ProofOfAddressURL)
			}
			profile.ProofOfAddressURL = uploadID
		} else if documentType == "id_card" {
			// Delete old file if exists
			if profile.IDCardURL != "" {
				s.storageSvc.DeleteFile(profile.IDCardURL)
			}
			profile.IDCardURL = uploadID
		}

		// Recalculate tier
		profile.Tier = s.calculateTier(profile)

		// Save or update
		if profile.ID == uuid.Nil {
			return s.repo.Create(tx, profile)
		}
		return s.repo.Update(tx, profile)
	})

	if err != nil {
		// Cleanup uploaded file if database update fails
		s.storageSvc.DeleteFile(uploadID)
		return "", err
	}

	return uploadID, nil
}
