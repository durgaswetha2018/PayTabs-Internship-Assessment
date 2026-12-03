package main

import "time"

// TransactionRequest represents an incoming transaction.
type TransactionRequest struct {
    CardNumber string  `json:"card_number"`
    PIN        string  `json:"pin"`
    Amount     float64 `json:"amount"`
    Type       string  `json:"type"`
}

// Transaction represents a processed banking transaction.
type Transaction struct {
    ID        string    `json:"id"`
    CardLast4 string    `json:"card_last4"`
    Type      string    `json:"type"`
    Amount    float64   `json:"amount"`
    Status    string    `json:"status"`
    Message   string    `json:"message"`
    CreatedAt time.Time `json:"created_at"`
}

// Card represents a customer's stored card.
type Card struct {
    CardNumberHash string
    PINHash        string
    Balance        float64
    CustomerID     string
}

// Customer represents a banking customer.
type Customer struct {
    ID       string `json:"id"`
    Username string `json:"username"`
    Role     string `json:"role"`
}

// APIResponse represents a standard API response.
type APIResponse struct {
    ResponseCode string      `json:"responseCode"`
    Message      string      `json:"message"`
    Data         interface{} `json:"data,omitempty"`
}
