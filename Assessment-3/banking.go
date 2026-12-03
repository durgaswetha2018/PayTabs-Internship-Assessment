package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

func processBankingTransaction(req TransactionRequest) Transaction {
	mu.Lock()
	defer mu.Unlock()

	req.CardNumber = strings.TrimSpace(req.CardNumber)
	req.Type = strings.ToLower(strings.TrimSpace(req.Type))

	cardHash := hashCardNumber(req.CardNumber)
	card, exists := cards[cardHash]

	transaction := Transaction{
		ID:        fmt.Sprintf("TXN-%d", time.Now().UnixNano()),
		CardLast4: getLastFourDigits(req.CardNumber),
		Type:      req.Type,
		Amount:    req.Amount,
		Status:    "DECLINED",
		CreatedAt: time.Now(),
	}

	if exists {
		transaction.CustomerID = card.CustomerID
	}

	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount <= 0 {
		transaction.Message = "Invalid transaction amount"
		transactions = append(transactions, transaction)
		return transaction
	}

	if req.Type != "withdraw" && req.Type != "topup" {
		transaction.Message = "Invalid transaction type"
		transactions = append(transactions, transaction)
		return transaction
	}

	if !exists {
		transaction.Message = "Invalid card"
		transactions = append(transactions, transaction)
		return transaction
	}

	if !verifyPIN(req.PIN, card.PINHash) {
		transaction.Message = "Invalid PIN"
		transactions = append(transactions, transaction)
		return transaction
	}

	if req.Type == "withdraw" {
		if card.Balance < req.Amount {
			transaction.Message = "Insufficient balance"
			transactions = append(transactions, transaction)
			return transaction
		}

		card.Balance -= req.Amount
	}

	if req.Type == "topup" {
		newBalance := card.Balance + req.Amount

		if math.IsInf(newBalance, 0) {
			transaction.Message = "Transaction amount exceeds supported balance"
			transactions = append(transactions, transaction)
			return transaction
		}

		card.Balance = newBalance
	}

	cards[cardHash] = card

	transaction.Status = "SUCCESS"
	transaction.Message = "Transaction processed successfully"

	transactions = append(transactions, transaction)

	return transaction
}
