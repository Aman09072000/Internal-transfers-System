package unit

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"internal-transfers/db"
)

func TestIsDuplicateKeyError_WithDuplicateKeyError(t *testing.T) {
	// Create a PostgreSQL duplicate key error (code 23505)
	pgErr := &pgconn.PgError{
		Code: "23505",
	}

	result := database.IsDuplicateKeyError(pgErr)

	if !result {
		t.Error("Expected IsDuplicateKeyError to return true for duplicate key error")
	}
}

func TestIsDuplicateKeyError_WithOtherError(t *testing.T) {
	// Create a different PostgreSQL error
	pgErr := &pgconn.PgError{
		Code: "23503", // Foreign key violation
	}

	result := database.IsDuplicateKeyError(pgErr)

	if result {
		t.Error("Expected IsDuplicateKeyError to return false for non-duplicate key error")
	}
}

func TestIsDuplicateKeyError_WithGenericError(t *testing.T) {
	// Create a generic error
	err := errors.New("some generic error")

	result := database.IsDuplicateKeyError(err)

	if result {
		t.Error("Expected IsDuplicateKeyError to return false for generic error")
	}
}

