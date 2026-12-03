package main

import "time"

type TransactionRequest struct {
	CardNumber string  `json:"card_number"`
	PIN        string  `json:"pin"`
	Amount     float64 `json:"amount"`
	Type       string  `json:"type"`
}

type Transaction struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customer_id"`
	CardLast4  string    `json:"card_last4"`
	Type       string    `json:"type"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}

type Card struct {
	CardNumberHash string
	CardLast4      string
	PINHash        string
	Balance        float64
	CustomerID     string
}

type Customer struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type APIResponse struct {
	ResponseCode string      `json:"responseCode"`
	Message      string      `json:"message"`
	Data         interface{} `json:"data,omitempty"`
}
