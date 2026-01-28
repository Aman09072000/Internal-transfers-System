package main

import (
	endpoints "internal-transfers/constants"
	database "internal-transfers/db"
	"internal-transfers/db/models"
	"internal-transfers/dtos"
	account_service "internal-transfers/service"
	"internal-transfers/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// init initializes the application configuration and database schema
func init() {
	// Load configuration from config.yaml
	viper.AddConfigPath("./config")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.ReadInConfig()

	// Initialize logger
	zap.ReplaceGlobals(zap.Must(zap.NewDevelopment()))

	// Auto-migrate database schema
	db, err := database.GetDb()
	if err != nil {
		zap.L().Panic("Error occurred while trying to auto migrate", zap.Error(err))
	}
	zap.L().Debug("Migrating schema")
	db.AutoMigrate(&models.Account{}, &models.Transaction{})
	database.Close(db)
}

func main() {
	app := fiber.New()

	// Health check endpoint
	app.Get(endpoints.HEALTH_CHECK, func(c *fiber.Ctx) error {
		zap.L().Info("Health check request received")
		return c.SendString("Hello, World!")
	})

	// Get account by ID endpoint
	app.Get(endpoints.GET_ACCOUNT, func(c *fiber.Ctx) error {
		accountId, err := c.ParamsInt("accountId")
		if err != nil {
			zap.L().Error("Invalid account ID parameter", zap.Error(err))
			return fiber.NewError(400, "Invalid type for accountId")
		}
		zap.L().Info("Get account request", zap.Int64("account_id", int64(accountId)))
		response, err := account_service.GetAccount(int64(accountId))
		if err != nil {
			zap.L().Error("Failed to get account", zap.Int64("account_id", int64(accountId)), zap.Error(err))
			return err
		}
		zap.L().Info("Account retrieved successfully", zap.Int64("account_id", int64(accountId)))
		return c.Status(200).JSON(response)
	})

	// Create new account endpoint
	app.Post(endpoints.CREATE_ACCOUNT, func(c *fiber.Ctx) error {
		body := new(dtos.CreateAccountDto)
		if err := c.BodyParser(body); err != nil {
			zap.L().Error("Error occurred while parsing body", zap.Error(err))
			return fiber.ErrInternalServerError
		}
		if validation_err := utils.ValidateStruct(body); len(validation_err) > 0 {
			zap.L().Warn("Validation failed for create account", zap.Any("errors", validation_err))
			return c.Status(400).JSON(validation_err)
		}
		zap.L().Info("Creating account", zap.Int64("account_id", body.AccountId))
		if err := account_service.CreateAccount(body); err != nil {
			zap.L().Error("Failed to create account", zap.Int64("account_id", body.AccountId), zap.Error(err))
			return err
		}
		zap.L().Info("Account created successfully", zap.Int64("account_id", body.AccountId))
		return c.SendStatus(201)
	})

	// Transfer funds between accounts endpoint
	app.Post(endpoints.TRANSFER, func(c *fiber.Ctx) error {
		body := new(dtos.CreateTransactionDto)
		if err := c.BodyParser(body); err != nil {
			zap.L().Error("Error occurred while parsing body", zap.Error(err))
			return fiber.ErrInternalServerError
		}
		if validation_err := utils.ValidateStruct(body); len(validation_err) > 0 {
			zap.L().Warn("Validation failed for transfer", zap.Any("errors", validation_err))
			return c.Status(400).JSON(validation_err)
		}
		zap.L().Info("Processing transfer",
			zap.Int64("source_account_id", body.SourceAccountId),
			zap.Int64("destination_account_id", body.DestinationAccountId),
			zap.String("amount", body.Amount.String()))
		if err := account_service.TransferFunds(body); err != nil {
			zap.L().Error("Transfer failed",
				zap.Int64("source_account_id", body.SourceAccountId),
				zap.Int64("destination_account_id", body.DestinationAccountId),
				zap.String("amount", body.Amount.String()),
				zap.Error(err))
			return err
		}
		zap.L().Info("Transfer completed successfully",
			zap.Int64("source_account_id", body.SourceAccountId),
			zap.Int64("destination_account_id", body.DestinationAccountId),
			zap.String("amount", body.Amount.String()))
		return c.SendStatus(201)
	})

	app.Listen(":" + viper.GetString("app.port"))
}
