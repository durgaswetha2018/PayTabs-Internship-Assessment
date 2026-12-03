# PayTabs Banking Transaction API

A secure banking transaction processing backend developed using Go (Golang). This project demonstrates transaction processing, PIN authentication, balance management, and transaction history.

## Technologies Used

- Go (Golang)
- REST API
- HTTP / JSON
- bcrypt password hashing
- Go standard library
- GitHub Codespaces

## Key Features

- Secure PIN verification using bcrypt
- Deposit and withdrawal processing
- Balance validation
- Insufficient balance prevention
- Card blocking validation
- Transaction history retrieval
- Unique transaction IDs
- JSON-based REST APIs
- Automated unit testing
- Thread-safe in-memory storage

## Architecture

The application follows a modular structure:

- `main.go` – Application entry point and API routes
- `models.go` – Card and transaction data models
- `security.go` – PIN hashing and verification
- `storage.go` – In-memory data storage
- `transaction.go` – Core transaction processing logic
- `handlers.go` – HTTP request handlers
- `transaction_test.go` – Automated unit tests

## API Endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/transaction` | Process deposit or withdrawal |
| GET | `/api/card/balance/{cardNumber}` | Retrieve card balance |
| GET | `/api/card/transactions/{cardNumber}` | Retrieve transaction history |

## Demo Credentials

- Card Number: 1234567890123456
- PIN: 1234

Demo credentials are for local testing only.

## Run the Project

```bash
go mod tidy
go run .
```

## Run Automated Tests

```bash
go test ./...
```

## Security Features

- PINs are hashed using bcrypt.
- Incorrect PINs are rejected.
- Transactions validate positive amounts.
- Withdrawals check available balance.
- Storage operations use synchronization.

## Current Limitations

- Uses in-memory storage; data resets when the application restarts.
- Demo card details are hardcoded.
- Balance and transaction-history endpoints need additional authentication before production use.
- This is an educational proof of concept, not a production banking system.

## Future Enhancements

- Database integration
- JWT-based authentication
- Role-based access control
- Persistent transaction records
- Enhanced audit logging

## Project Purpose

Developed as a banking transaction processing proof of concept to demonstrate Go programming, REST API development, secure PIN verification, transaction validation, and automated testing.