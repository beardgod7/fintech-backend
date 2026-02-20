package transaction

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Service interface {
	Deposit(userID uuid.UUID, req DepositRequest) (*TransactionResponse, error)
	Withdraw(userID uuid.UUID, req WithdrawRequest) (*TransactionResponse, error)
	Transfer(userID uuid.UUID, req TransferRequest) (*TransactionResponse, error)
	GetTransactionHistory(userID uuid.UUID, accountID *uuid.UUID, page, pageSize int) (*TransactionHistoryResponse, error)
}

type service struct {
	db          *gorm.DB
	repo        Repository
	accountRepo AccountRepository
}

type AccountRepository interface {
	FindByID(tx *gorm.DB, id uuid.UUID) (*Account, error)
	FindByAccountNumber(tx *gorm.DB, accountNumber string) (*Account, error)
	UpdateBalance(tx *gorm.DB, accountID uuid.UUID, newBalance float64) error
}

type Account struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	AccountNumber string
	Balance       float64
}

func NewService(db *gorm.DB, repo Repository, accountRepo AccountRepository) Service {
	return &service{db, repo, accountRepo}
}

func (s *service) Deposit(userID uuid.UUID, req DepositRequest) (*TransactionResponse, error) {
	var txn *Transaction

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Check idempotency - if transaction already exists, return it
		existing, err := s.repo.FindByIdempotencyKey(tx, req.IdempotencyKey)
		if err != nil {
			return err
		}
		if existing != nil {
			txn = existing
			return nil
		}

		// Lock account row for update (prevents race conditions)
		account, err := s.accountRepo.FindByID(tx.Clauses(clause.Locking{Strength: "UPDATE"}), req.AccountID)
		if err != nil {
			return err
		}

		// Verify account belongs to user
		if account.UserID != userID {
			return errors.New("account does not belong to user")
		}

		balanceBefore := account.Balance
		balanceAfter := balanceBefore + req.Amount

		// Create transaction record
		txn = &Transaction{
			IdempotencyKey: req.IdempotencyKey,
			UserID:         userID,
			AccountID:      req.AccountID,
			Type:           TypeDeposit,
			Amount:         req.Amount,
			BalanceBefore:  balanceBefore,
			BalanceAfter:   balanceAfter,
			Status:         StatusCompleted,
			Narration:      req.Narration,
		}

		if err := s.repo.Create(tx, txn); err != nil {
			return err
		}

		// Update account balance
		if err := s.accountRepo.UpdateBalance(tx, req.AccountID, balanceAfter); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return toTransactionResponse(txn), nil
}

func (s *service) Withdraw(userID uuid.UUID, req WithdrawRequest) (*TransactionResponse, error) {
	var txn *Transaction

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Check idempotency
		existing, err := s.repo.FindByIdempotencyKey(tx, req.IdempotencyKey)
		if err != nil {
			return err
		}
		if existing != nil {
			txn = existing
			return nil
		}

		// Lock account row for update
		account, err := s.accountRepo.FindByID(tx.Clauses(clause.Locking{Strength: "UPDATE"}), req.AccountID)
		if err != nil {
			return err
		}

		// Verify account belongs to user
		if account.UserID != userID {
			return errors.New("account does not belong to user")
		}

		// Check sufficient balance
		if account.Balance < req.Amount {
			return errors.New("insufficient funds")
		}

		balanceBefore := account.Balance
		balanceAfter := balanceBefore - req.Amount

		// Create transaction record
		txn = &Transaction{
			IdempotencyKey: req.IdempotencyKey,
			UserID:         userID,
			AccountID:      req.AccountID,
			Type:           TypeWithdraw,
			Amount:         req.Amount,
			BalanceBefore:  balanceBefore,
			BalanceAfter:   balanceAfter,
			Status:         StatusCompleted,
			Narration:      req.Narration,
		}

		if err := s.repo.Create(tx, txn); err != nil {
			return err
		}

		// Update account balance
		if err := s.accountRepo.UpdateBalance(tx, req.AccountID, balanceAfter); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return toTransactionResponse(txn), nil
}

func (s *service) Transfer(userID uuid.UUID, req TransferRequest) (*TransactionResponse, error) {
	var txn *Transaction

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Check idempotency
		existing, err := s.repo.FindByIdempotencyKey(tx, req.IdempotencyKey)
		if err != nil {
			return err
		}
		if existing != nil {
			txn = existing
			return nil
		}

		// Lock sender account row for update
		senderAccount, err := s.accountRepo.FindByID(tx.Clauses(clause.Locking{Strength: "UPDATE"}), req.AccountID)
		if err != nil {
			return err
		}

		// Verify account belongs to user
		if senderAccount.UserID != userID {
			return errors.New("account does not belong to user")
		}

		// Check sufficient balance
		if senderAccount.Balance < req.Amount {
			return errors.New("insufficient funds")
		}

		senderBalanceBefore := senderAccount.Balance
		senderBalanceAfter := senderBalanceBefore - req.Amount

		// Check if recipient account exists in our system
		recipientAccount, err := s.accountRepo.FindByAccountNumber(tx.Clauses(clause.Locking{Strength: "UPDATE"}), req.RecipientAccountNumber)
		isInternalTransfer := err == nil && recipientAccount != nil

		// Create sender's debit transaction
		txn = &Transaction{
			IdempotencyKey:         req.IdempotencyKey,
			UserID:                 userID,
			AccountID:              req.AccountID,
			Type:                   TypeTransfer,
			Amount:                 req.Amount,
			BalanceBefore:          senderBalanceBefore,
			BalanceAfter:           senderBalanceAfter,
			Status:                 StatusCompleted,
			Narration:              req.Narration,
			RecipientName:          req.RecipientName,
			RecipientAccountNumber: req.RecipientAccountNumber,
			RecipientBank:          req.RecipientBank,
		}

		if err := s.repo.Create(tx, txn); err != nil {
			return err
		}

		// Update sender balance
		if err := s.accountRepo.UpdateBalance(tx, req.AccountID, senderBalanceAfter); err != nil {
			return err
		}

		// If internal transfer, credit recipient account
		if isInternalTransfer {
			recipientBalanceBefore := recipientAccount.Balance
			recipientBalanceAfter := recipientBalanceBefore + req.Amount

			// Create recipient's credit transaction
			recipientTxn := &Transaction{
				IdempotencyKey:         req.IdempotencyKey + "-recipient", // Unique key for recipient
				UserID:                 recipientAccount.UserID,
				AccountID:              recipientAccount.ID,
				Type:                   TypeDeposit, // Credit shows as deposit
				Amount:                 req.Amount,
				BalanceBefore:          recipientBalanceBefore,
				BalanceAfter:           recipientBalanceAfter,
				Status:                 StatusCompleted,
				Narration:              fmt.Sprintf("Transfer from %s", senderAccount.AccountNumber),
				RecipientName:          "", // Not applicable for credit
				RecipientAccountNumber: senderAccount.AccountNumber,
				RecipientBank:          "Internal Transfer",
			}

			if err := s.repo.Create(tx, recipientTxn); err != nil {
				return err
			}

			// Update recipient balance
			if err := s.accountRepo.UpdateBalance(tx, recipientAccount.ID, recipientBalanceAfter); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return toTransactionResponse(txn), nil
}

func (s *service) GetTransactionHistory(userID uuid.UUID, accountID *uuid.UUID, page, pageSize int) (*TransactionHistoryResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	var transactions []Transaction
	var total int64
	var err error

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if accountID != nil {
			transactions, total, err = s.repo.FindByAccountID(tx, *accountID, pageSize, offset)
		} else {
			transactions, total, err = s.repo.FindByUserID(tx, userID, pageSize, offset)
		}
		return err
	})

	if err != nil {
		return nil, err
	}

	responses := make([]TransactionResponse, len(transactions))
	for i, txn := range transactions {
		responses[i] = *toTransactionResponse(&txn)
	}

	return &TransactionHistoryResponse{
		Transactions: responses,
		Total:        total,
	}, nil
}

func toTransactionResponse(txn *Transaction) *TransactionResponse {
	return &TransactionResponse{
		ID:               txn.ID,
		Type:             txn.Type,
		Amount:           txn.Amount,
		BalanceBefore:    txn.BalanceBefore,
		BalanceAfter:     txn.BalanceAfter,
		Status:           txn.Status,
		Reference:        txn.Reference,
		Narration:        txn.Narration,
		RecipientName:    txn.RecipientName,
		RecipientAccount: txn.RecipientAccountNumber,
		RecipientBank:    txn.RecipientBank,
		CreatedAt:        txn.CreatedAt.Format(time.RFC3339),
	}
}
