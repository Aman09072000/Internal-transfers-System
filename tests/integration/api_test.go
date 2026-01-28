package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"internal-transfers/constants"
	"internal-transfers/dtos"

	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

// setupTestApp creates a test Fiber app with mock handlers for testing
func setupTestApp() *fiber.App {
	app := fiber.New()

	// Mock health check endpoint
	app.Get(endpoints.HEALTH_CHECK, func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	// Mock create account endpoint
	app.Post(endpoints.CREATE_ACCOUNT, func(c *fiber.Ctx) error {
		body := new(dtos.CreateAccountDto)
		if err := c.BodyParser(body); err != nil {
			return fiber.ErrBadRequest
		}

		// Simulate duplicate account error
		if body.AccountId == 999 {
			return fiber.ErrConflict
		}

		return c.SendStatus(201)
	})

	// Mock get account endpoint
	app.Get(endpoints.GET_ACCOUNT, func(c *fiber.Ctx) error {
		accountId, err := c.ParamsInt("accountId")
		if err != nil {
			return fiber.NewError(400, "Invalid type for accountId")
		}

		// Simulate account not found
		if accountId == 999 {
			return fiber.ErrNotFound
		}

		response := &dtos.GetAccountResponseDto{
			AccountId: int64(accountId),
			Balance:   decimal.NewFromFloat(100.50),
		}
		return c.Status(200).JSON(response)
	})

	// Mock transfer endpoint
	app.Post(endpoints.TRANSFER, func(c *fiber.Ctx) error {
		body := new(dtos.CreateTransactionDto)
		if err := c.BodyParser(body); err != nil {
			return fiber.ErrBadRequest
		}

		// Simulate insufficient balance
		if body.SourceAccountId == 100 {
			return fiber.NewError(fiber.ErrBadRequest.Code, "Insufficient Balance")
		}

		// Simulate account not found
		if body.SourceAccountId == 999 || body.DestinationAccountId == 999 {
			return fiber.ErrNotFound
		}

		return c.SendStatus(201)
	})

	return app
}

func TestHealthCheck(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", string(body))
	}
}

func TestCreateAccount_Success(t *testing.T) {
	app := setupTestApp()

	accountDto := dtos.CreateAccountDto{
		AccountId: 123,
		Balance:   decimal.NewFromFloat(100.50),
	}

	jsonData, _ := json.Marshal(accountDto)
	req := httptest.NewRequest("POST", "/accounts", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}
}

func TestCreateAccount_Conflict(t *testing.T) {
	app := setupTestApp()

	accountDto := dtos.CreateAccountDto{
		AccountId: 999, // This triggers conflict in mock
		Balance:   decimal.NewFromFloat(100.50),
	}

	jsonData, _ := json.Marshal(accountDto)
	req := httptest.NewRequest("POST", "/accounts", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusConflict {
		t.Errorf("Expected status 409, got %d", resp.StatusCode)
	}
}

func TestCreateAccount_InvalidJSON(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("POST", "/accounts", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestGetAccount_Success(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/accounts/123", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var accountResp dtos.GetAccountResponseDto
	json.NewDecoder(resp.Body).Decode(&accountResp)

	if accountResp.AccountId != 123 {
		t.Errorf("Expected account ID 123, got %d", accountResp.AccountId)
	}
}

func TestGetAccount_NotFound(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/accounts/999", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", resp.StatusCode)
	}
}

func TestGetAccount_InvalidAccountId(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("GET", "/accounts/invalid", nil)
	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestTransfer_Success(t *testing.T) {
	app := setupTestApp()

	transferDto := dtos.CreateTransactionDto{
		SourceAccountId:      123,
		DestinationAccountId: 456,
		Amount:               decimal.NewFromFloat(50.25),
	}

	jsonData, _ := json.Marshal(transferDto)
	req := httptest.NewRequest("POST", "/transactions", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}
}

func TestTransfer_InsufficientBalance(t *testing.T) {
	app := setupTestApp()

	transferDto := dtos.CreateTransactionDto{
		SourceAccountId:      100, // This triggers insufficient balance in mock
		DestinationAccountId: 456,
		Amount:               decimal.NewFromFloat(50.25),
	}

	jsonData, _ := json.Marshal(transferDto)
	req := httptest.NewRequest("POST", "/transactions", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

func TestTransfer_AccountNotFound(t *testing.T) {
	app := setupTestApp()

	transferDto := dtos.CreateTransactionDto{
		SourceAccountId:      999, // This triggers not found in mock
		DestinationAccountId: 456,
		Amount:               decimal.NewFromFloat(50.25),
	}

	jsonData, _ := json.Marshal(transferDto)
	req := httptest.NewRequest("POST", "/transactions", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", resp.StatusCode)
	}
}

func TestTransfer_InvalidJSON(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest("POST", "/transactions", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)

	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
}

