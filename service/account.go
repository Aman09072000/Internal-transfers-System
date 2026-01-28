package account_service

import (
	database "internal-transfers/db"
	"internal-transfers/dtos"
	repository "internal-transfers/repository"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CreateAccount creates a new account with the given account ID and initial balance
func CreateAccount(body *dtos.CreateAccountDto) error {
	return repository.CreateAccount(body.AccountId, body.Balance)
}

// GetAccount retrieves account information by account ID
func GetAccount(accountId int64) (*dtos.GetAccountResponseDto, error) {
	account, err := repository.GetAccount(accountId)
	if err != nil {
		return nil, err
	}
	return &dtos.GetAccountResponseDto{
		AccountId: account.AccountId,
		Balance:   account.Balance,
	}, nil
}

// TransferFunds transfers money from source account to destination account
// This operation is atomic and ensures data consistency using database transactions
func TransferFunds(body *dtos.CreateTransactionDto) error {
	db, err := database.GetDb()
	if err != nil {
		zap.L().Error("Could not connect to db", zap.Error(err), zap.Any("body", body))
		return fiber.ErrInternalServerError
	}

	// Validate source account exists and has sufficient balance
	sourceAccount, err := repository.GetAccount(body.SourceAccountId)
	if err != nil {
		zap.L().Error("Error fetching source account", zap.Error(err), zap.Int64("sourceAccountId", body.SourceAccountId))
		return err
	}
	if sourceAccount.Balance.Cmp(body.Amount) == -1 {
		zap.L().Error("insufficient balance in source account")
		return fiber.NewError(fiber.ErrBadRequest.Code, "Insufficient Balance")
	}

	// Validate destination account exists
	_, err = repository.GetAccount(body.DestinationAccountId)
	if err != nil {
		zap.L().Error("Error fetching destination account", zap.Error(err), zap.Int64("destinationAccountId", body.DestinationAccountId))
		return err
	}

	// Execute transfer in a database transaction to ensure atomicity
	err = db.Transaction(func(tx *gorm.DB) error {
		// Create transaction record
		if err = repository.CreateTransaction(body.SourceAccountId, body.DestinationAccountId, body.Amount); err != nil {
			return err
		}

		// Debit from source account
		if err = repository.DebitFunds(body.SourceAccountId, body.Amount); err != nil {
			return err
		}

		// Credit to destination account
		if err = repository.CreditFunds(body.DestinationAccountId, body.Amount); err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		zap.L().Error("Transaction failed", zap.Error(err))
		return fiber.ErrInternalServerError
	}

	return nil
}
