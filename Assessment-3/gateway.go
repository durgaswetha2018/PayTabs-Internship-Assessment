package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// routeTransaction validates and routes transactions.
func routeTransaction(req TransactionRequest) Transaction {

	cardNumber := strings.TrimSpace(req.CardNumber)
	transactionType := strings.ToLower(strings.TrimSpace(req.Type))

	if cardNumber == "" || strings.TrimSpace(req.PIN) == "" ||
		transactionType == "" {
		return createDeclinedTransaction(cardNumber, transactionType, "Required fields are missing")
	}

	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount <= 0 {
		return createDeclinedTransaction(cardNumber, transactionType, "Amount must be positive")
	}

	if transactionType != "withdraw" && transactionType != "topup" {
		return createDeclinedTransaction(cardNumber, transactionType, "Invalid transaction type")
	}

	if len(cardNumber) != 16 {
		return createDeclinedTransaction(cardNumber, transactionType, "Invalid card number format")
	}

	for _, digit := range cardNumber {
		if digit < '0' || digit > '9' {
			return createDeclinedTransaction(cardNumber, transactionType, "Invalid card number format")
		}
	}

	if !strings.HasPrefix(cardNumber, "4") {
		return createDeclinedTransaction(cardNumber, transactionType, "Card range not supported")
	}

	req.CardNumber = cardNumber
	req.Type = transactionType

	return processBankingTransaction(req)
}

// createDeclinedTransaction records declined transactions.
func createDeclinedTransaction(cardNumber, transactionType, reason string) Transaction {

	transaction := Transaction{
		ID:        fmt.Sprintf("TXN-%d", time.Now().UnixNano()),
		CardLast4: getLastFourDigits(cardNumber),
		Type:      transactionType,
		Status:    "DECLINED",
		Message:   reason,
		CreatedAt: time.Now(),
	}

	addTransaction(transaction)

	return transaction
}
