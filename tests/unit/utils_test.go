package unit

import (
	"internal-transfers/dtos"
	"internal-transfers/utils"
	"testing"

	"github.com/shopspring/decimal"
)

func TestValidateStruct_ValidCreateAccountDto(t *testing.T) {
	validDto := &dtos.CreateAccountDto{
		AccountId: 123,
		Balance:   decimal.NewFromFloat(100.50),
	}

	errors := utils.ValidateStruct(validDto)

	if len(errors) != 0 {
		t.Errorf("Expected no validation errors, got %d errors", len(errors))
	}
}

func TestValidateStruct_MissingAccountId(t *testing.T) {
	invalidDto := &dtos.CreateAccountDto{
		Balance: decimal.NewFromFloat(100.50),
	}

	errors := utils.ValidateStruct(invalidDto)

	if len(errors) == 0 {
		t.Error("Expected validation errors for missing account_id, got none")
	}
}

func TestValidateStruct_ValidCreateTransactionDto(t *testing.T) {
	validDto := &dtos.CreateTransactionDto{
		SourceAccountId:      123,
		DestinationAccountId: 456,
		Amount:               decimal.NewFromFloat(50.25),
	}

	errors := utils.ValidateStruct(validDto)

	if len(errors) != 0 {
		t.Errorf("Expected no validation errors, got %d errors", len(errors))
	}
}

func TestValidateStruct_MissingSourceAccountId(t *testing.T) {
	invalidDto := &dtos.CreateTransactionDto{
		DestinationAccountId: 456,
		Amount:               decimal.NewFromFloat(50.25),
	}

	errors := utils.ValidateStruct(invalidDto)

	if len(errors) == 0 {
		t.Error("Expected validation errors for missing source_account_id, got none")
	}
}

func TestValidateStruct_MissingDestinationAccountId(t *testing.T) {
	invalidDto := &dtos.CreateTransactionDto{
		SourceAccountId: 123,
		Amount:          decimal.NewFromFloat(50.25),
	}

	errors := utils.ValidateStruct(invalidDto)

	if len(errors) == 0 {
		t.Error("Expected validation errors for missing destination_account_id, got none")
	}
}

func TestValidateStruct_AllFieldsPresent(t *testing.T) {
	validDto := &dtos.CreateTransactionDto{
		SourceAccountId:      123,
		DestinationAccountId: 456,
		Amount:               decimal.NewFromFloat(0.01),
	}

	errors := utils.ValidateStruct(validDto)

	if len(errors) != 0 {
		t.Errorf("Expected no validation errors, got %d errors", len(errors))
	}
}

