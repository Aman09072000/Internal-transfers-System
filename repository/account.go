package repository

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	database "internal-transfers/db"
	"internal-transfers/db/models"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateAccount creates a new account in the database
func CreateAccount(accountId int64, balance decimal.Decimal) error {
	db, err := database.GetDb()
	if err != nil {
		zap.L().Error("Could not connect to db", zap.Error(err), zap.Any("accountId", accountId))
		return fiber.ErrInternalServerError
	}
	account := &models.Account{
		AccountId: accountId,
		Balance:   balance,
	}
	result := db.Create(account)
	if err := result.Error; err != nil {
		zap.L().Error("Error occurred while trying to insert account record", zap.Error(err))
		if database.IsDuplicateKeyError(err) {
			return fiber.ErrConflict
		}
		return fiber.ErrInternalServerError
	}
	return nil
}

// GetAccount retrieves an account from the database by account ID
func GetAccount(accountId int64) (*models.Account, error) {
	db, err := database.GetDb()
	if err != nil {
		zap.L().Error("Could not connect to db", zap.Error(err), zap.Any("accountId", accountId))
		return nil, fiber.ErrInternalServerError
	}
	account := new(models.Account)
	err = db.First(&account, "account_id = ?", accountId).Select("account_id", "balance").Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.ErrNotFound
		}
		return nil, fiber.ErrInternalServerError
	}
	return account, nil
}

// DebitFunds deducts the specified amount from an account
// Uses row-level locking to prevent race conditions
func DebitFunds(accountId int64, amount decimal.Decimal) error {
	db, err := database.GetDb()
	if err != nil {
		zap.L().Error("Could not connect to db", zap.Error(err), zap.Any("accountId", accountId))
		return fiber.ErrInternalServerError
	}
	// Apply SHARE lock to prevent concurrent modifications
	results := db.Clauses(clause.Locking{
		Strength: "SHARE",
		Table:    clause.Table{Name: clause.CurrentTable},
	}).
		Model(&models.Account{}).Where("account_id = ?", accountId).Update("balance",
		gorm.Expr("balance - ?", amount))
	return results.Error
}

// CreditFunds adds the specified amount to an account
// Uses row-level locking to prevent race conditions
func CreditFunds(accountId int64, amount decimal.Decimal) error {
	db, err := database.GetDb()
	if err != nil {
		zap.L().Error("Could not connect to db", zap.Error(err), zap.Any("accountId", accountId))
		return fiber.ErrInternalServerError
	}
	// Apply SHARE lock to prevent concurrent modifications
	results := db.Clauses(clause.Locking{
		Strength: "SHARE",
		Table:    clause.Table{Name: clause.CurrentTable},
	}).
		Model(&models.Account{}).Where("account_id = ?", accountId).Update("balance",
		gorm.Expr("balance + ?", amount))
	return results.Error
}
