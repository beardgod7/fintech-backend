package account

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	CreateAccount(userID uuid.UUID, req CreateAccountRequest) (*AccountResponse, error)
	GetUserAccounts(userID uuid.UUID) (*AccountListResponse, error)
}

type service struct {
	db          *gorm.DB
	repo        Repository
	profileRepo ProfileRepository
}

type ProfileRepository interface {
	FindByUserID(tx *gorm.DB, userID uuid.UUID) (ProfileInfo, error)
}

type ProfileInfo struct {
	FullName          string
	ProofOfAddressURL string
	IDCardURL         string
}

func NewService(db *gorm.DB, repo Repository, profileRepo ProfileRepository) Service {
	return &service{db, repo, profileRepo}
}

func (s *service) CreateAccount(userID uuid.UUID, req CreateAccountRequest) (*AccountResponse, error) {
	// Validate account type
	if req.AccountType != Savings && req.AccountType != Current && req.AccountType != Domiciliary {
		return nil, errors.New("invalid account type. must be: savings, current, or domiciliary")
	}

	var account *Account
	var fullName string

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Check if user already has this account type
		hasAccountType, err := s.repo.UserHasAccountType(tx, userID, req.AccountType)
		if err != nil {
			return err
		}
		if hasAccountType {
			return fmt.Errorf("you already have a %s account", req.AccountType)
		}

		// Check if user has completed profile
		profile, err := s.profileRepo.FindByUserID(tx, userID)
		if err != nil {
			return errors.New("please complete your profile before creating an account")
		}

		if profile.FullName == "" {
			return errors.New("please add your full name to your profile before creating an account")
		}

		fullName = profile.FullName

		// Generate unique account number
		accountNumber, err := s.generateAccountNumber(tx)
		if err != nil {
			return err
		}

		// Set currency based on account type
		currency := "NGN"
		if req.AccountType == Domiciliary {
			currency = "USD"
		}

		account = &Account{
			UserID:        userID,
			AccountNumber: accountNumber,
			AccountType:   req.AccountType,
			Balance:       0,
			Currency:      currency,
			IsActive:      true,
		}

		return s.repo.Create(tx, account)
	})

	if err != nil {
		return nil, err
	}

	return &AccountResponse{
		ID:            account.ID,
		UserID:        account.UserID,
		FullName:      fullName,
		AccountNumber: account.AccountNumber,
		AccountType:   account.AccountType,
		Balance:       account.Balance,
		Currency:      account.Currency,
		IsActive:      account.IsActive,
		CreatedAt:     account.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *service) GetUserAccounts(userID uuid.UUID) (*AccountListResponse, error) {
	var accounts []Account
	var fullName string

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		accounts, err = s.repo.FindByUserID(tx, userID)
		if err != nil {
			return err
		}

		// Get full name from profile
		profile, err := s.profileRepo.FindByUserID(tx, userID)
		if err == nil {
			fullName = profile.FullName
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	accountResponses := make([]AccountResponse, len(accounts))
	for i, acc := range accounts {
		accountResponses[i] = AccountResponse{
			ID:            acc.ID,
			UserID:        acc.UserID,
			FullName:      fullName,
			AccountNumber: acc.AccountNumber,
			AccountType:   acc.AccountType,
			Balance:       acc.Balance,
			Currency:      acc.Currency,
			IsActive:      acc.IsActive,
			CreatedAt:     acc.CreatedAt.Format(time.RFC3339),
		}
	}

	return &AccountListResponse{
		Accounts: accountResponses,
	}, nil
}

func (s *service) generateAccountNumber(tx *gorm.DB) (string, error) {
	maxAttempts := 10
	for i := 0; i < maxAttempts; i++ {
		// Generate 10-digit number starting with 50
		rand.Seed(time.Now().UnixNano())
		remaining := rand.Intn(100000000) // 8 digits
		accountNumber := fmt.Sprintf("50%08d", remaining)

		// Check if exists
		exists, err := s.repo.AccountNumberExists(tx, accountNumber)
		if err != nil {
			return "", err
		}

		if !exists {
			return accountNumber, nil
		}
	}

	return "", errors.New("failed to generate unique account number")
}
