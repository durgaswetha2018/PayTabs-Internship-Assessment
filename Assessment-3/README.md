# PayTabs Banking POC - Project 3

## Overview
A secure banking transaction simulation developed using Go (Golang).

## Technologies
- Go
- HTML, CSS and JavaScript
- Go standard library
- SHA-256 hashing
- In-memory storage

## Features
- Transaction gateway and routing
- Card validation
- Secure PIN verification
- Withdrawals and account top-ups
- Balance validation
- Transaction history
- Super Admin dashboard
- Customer dashboard
- Role-based authentication and access control

## Demo Credentials

| Role | Username | Password |
|---|---|---|
| Super Admin | admin | admin123 |
| Customer | durga | durga123 |

## API Endpoints
- GET /login
- POST /login
- POST /transaction
- POST /process
- GET /admin/dashboard
- GET /admin/transactions
- GET /customer/dashboard
- POST /customer/topup
- GET /logout

## Run the Application

go run .

## Run Tests

go test ./...

## Storage
This proof of concept uses in-memory storage. Data resets when the application restarts.

## Disclaimer
This is an educational proof of concept, not a production banking application.
