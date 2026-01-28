# Internal Transfers System

A robust internal transfers application built with Go that facilitates financial transactions between accounts with an HTTP interface.

## Features

- Create accounts with initial balance
- Query account balances
- Transfer funds between accounts
- Atomic transactions with data consistency guarantees
- Row-level locking to prevent race conditions
- Precise decimal arithmetic for financial calculations
- Comprehensive error handling and validation

## Dependencies

- **Go Version**: 1.23.1 or higher
- **PostgreSQL**: 14 or higher
- **Required Go Packages**: (automatically installed via `go mod download`)
  - Fiber v2 (HTTP framework)
  - GORM (ORM)
  - Viper (Configuration)
  - Zap (Logging)
  - Decimal (Precise financial calculations)

## Installation

### 1. Clone the Repository

```bash
git clone <repository-url>
cd internal-transfers
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Setup PostgreSQL Database

Create a user and database:

```bash
# Connect to PostgreSQL as superuser
psql -U postgres

# The application uses the default postgres database and postgres user
# Ensure your PostgreSQL installation has the postgres user with password 'admin'
# Or update config/config.yaml with your PostgreSQL credentials
```

### 4. Configure Application

Update `config/config.yaml` with your PostgreSQL credentials:

```yaml
app:
  env: dev
  port: 3000
db:
  host: localhost
  user: postgres
  password: admin
  name: postgres
  port: 5432
```

**Note**: The application will automatically create the required tables (`accounts` and `transactions`) on startup

## Running the Application

### Start the Server

```bash
go run main.go
```

The server will start on the port specified in `config.yaml` (default: 3000).

You should see output similar to:

```
Migrating schema
Server started on :3000
```

## API Documentation

### Base URL

```
http://localhost:3000
```

### Endpoints

#### 1. Health Check

**GET** `/`

Check if the server is running.

**Response:**
```
Hello, World!
```

---

#### 2. Create Account

**POST** `/accounts`

Create a new account with an initial balance.

**Request Body:**
```json
{
  "account_id": 123,
  "initial_balance": "100.23344"
}
```

**Success Response:**
- **Status Code**: 201 Created
- **Body**: Empty

**Error Responses:**
- **400 Bad Request**: Invalid input data or validation errors
- **409 Conflict**: Account with the same ID already exists
- **500 Internal Server Error**: Database or server error

**Example:**
```bash
curl -X POST http://localhost:3000/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 123,
    "initial_balance": "100.23344"
  }'
```

---

#### 3. Get Account

**GET** `/accounts/{account_id}`

Retrieve account information and balance.

**URL Parameters:**
- `account_id` (integer): The account ID

**Success Response:**
- **Status Code**: 200 OK
- **Body**:
```json
{
  "account_id": 123,
  "balance": "100.23344"
}
```

**Error Responses:**
- **400 Bad Request**: Invalid account ID format
- **404 Not Found**: Account does not exist
- **500 Internal Server Error**: Database or server error

**Example:**
```bash
curl http://localhost:3000/accounts/123
```

---

#### 4. Transfer Funds

**POST** `/transactions`

Transfer funds from one account to another.

**Request Body:**
```json
{
  "source_account_id": 123,
  "destination_account_id": 456,
  "amount": "100.12345"
}
```

**Success Response:**
- **Status Code**: 201 Created
- **Body**: Empty

**Error Responses:**
- **400 Bad Request**:
  - Invalid input data or validation errors
  - Insufficient balance in source account
- **404 Not Found**: Source or destination account does not exist
- **500 Internal Server Error**: Database or server error

**Example:**
```bash
curl -X POST http://localhost:3000/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "source_account_id": 123,
    "destination_account_id": 456,
    "amount": "50.12345"
  }'
```


## Testing

The project includes comprehensive unit and integration tests.

### Run All Tests

```bash
go test ./tests/...
```

### Run Unit Tests Only

```bash
go test ./tests/unit/...
```

### Run Integration Tests Only

```bash
go test ./tests/integration/...
```

### Run Tests with Verbose Output

```bash
go test -v ./tests/...
```

### Run Tests with Coverage

```bash
go test -cover ./tests/...
```

## Project Structure

```
internal-transfers/
├── config/
│   └── config.yaml          # Application configuration
├── constants/
│   └── endpoints.go         # API endpoint constants
├── db/
│   ├── db.go               # Database connection and utilities
│   └── models/
│       ├── account.go      # Account model
│       └── transaction.go  # Transaction model
├── dtos/
│   └── dtos.go             # Data Transfer Objects
├── repository/
│   ├── account.go          # Account data access layer
│   └── transaction.go      # Transaction data access layer
├── service/
│   └── account.go          # Business logic layer
├── tests/
│   ├── unit/               # Unit tests
│   │   ├── db_test.go
│   │   └── utils_test.go
│   └── integration/        # Integration tests
│       └── api_test.go
├── utils/
│   └── utils.go            # Utility functions
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── main.go                 # Application entry point
└── README.md               # This file
```

## Assumptions

1. **Currency**: All accounts use the same currency. No currency conversion is implemented.

2. **Authentication/Authorization**: No authentication or authorization mechanisms are implemented as per requirements.

3. **Account IDs**: Account IDs are provided by the client and must be unique positive integers.

4. **Decimal Precision**: Financial amounts use the `decimal.Decimal` type to avoid floating-point precision issues. The database stores amounts with precision of 7 digits and 4 decimal places.

5. **Transaction Atomicity**: All fund transfers are executed within database transactions to ensure atomicity. If any step fails, the entire transaction is rolled back.

6. **Concurrent Transactions**: Row-level locking (SHARE locks) is used to prevent race conditions when multiple transactions access the same accounts simultaneously.

7. **Negative Balances**: The system prevents negative balances by validating that the source account has sufficient funds before processing a transfer.

8. **Account Existence**: Both source and destination accounts must exist before a transfer can be processed.

9. **Database Schema**: The application automatically creates and migrates the database schema on startup using GORM's AutoMigrate feature.

10. **Logging**: The application uses structured logging (Zap) in development mode for debugging and monitoring.

## Technical Implementation Details

### Data Integrity and Consistency

- **Database Transactions**: All fund transfers use GORM transactions to ensure atomicity
- **Row-Level Locking**: SHARE locks prevent concurrent modifications to account balances
- **Validation**: Input validation using the validator/v10 library
- **Decimal Arithmetic**: Uses `shopspring/decimal` for precise financial calculations

### Error Handling

The application handles various error scenarios:
- Invalid input data (validation errors)
- Duplicate account creation
- Account not found
- Insufficient balance
- Database connection errors
- Transaction processing failures

All errors are logged with structured logging and appropriate HTTP status codes are returned to clients.

## Development

### Code Organization

The project follows a layered architecture:
- **Handlers** (main.go): HTTP request handling
- **Service Layer**: Business logic and orchestration
- **Repository Layer**: Data access and database operations
- **Models**: Database entity definitions
- **DTOs**: Request/response data structures

### Adding New Features

1. Define DTOs in `dtos/dtos.go`
2. Add database models in `db/models/`
3. Implement repository methods in `repository/`
4. Add business logic in `service/`
5. Create HTTP handlers in `main.go`
6. Add endpoint constants in `constants/endpoints.go`
7. Write tests in `tests/`

## Troubleshooting

### Database Connection Issues

If you encounter database connection errors:
1. Verify PostgreSQL is running: `pg_isready`
2. Check database credentials in `config/config.yaml`
3. Ensure the database exists: `psql -U postgres -l`
4. Check PostgreSQL logs for errors

### Port Already in Use

If port 3000 is already in use:
1. Change the port in `config/config.yaml`
2. Or stop the process using port 3000

### Migration Errors

If schema migration fails:
1. Check database user permissions
2. Manually create the database if it doesn't exist
3. Review application logs for specific error messages

## License

This project is provided as-is for educational and evaluation purposes.

