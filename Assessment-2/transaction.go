package main

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidCard       = errors.New("invalid card")
	ErrCardBlocked       = errors.New("card is blocked")
	ErrInvalidPIN        = errors.New("invalid PIN")
	ErrInsufficientFunds = errors.New("insufficient balance")
	ErrInvalidAmount     = errors.New("amount must be greater than zero")
	ErrInvalidType       = errors.New("invalid transaction type")
)

// ProcessTransaction validates and processes a card transaction.
func (s *Storage) ProcessTransaction(
	cardNumber string,
	pin string,
	transactionType string,
	amount int64,
) (Transaction, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	transaction := Transaction{
		ID:         fmt.Sprintf("TXN-%d", time.Now().UnixNano()),
		CardNumber: cardNumber,
		Type:       transactionType,
		Amount:     amount,
		Status:     "FAILED",
		CreatedAt:  time.Now().UTC(),
	}

	// Helper to record failed transactions.
	fail := func(err error) (Transaction, error) {
		s.transactions[cardNumber] = append(
			s.transactions[cardNumber],
			transaction,
		)
		return transaction, err
	}

	// Validate amount.
	if amount <= 0 {
		return fail(ErrInvalidAmount)
	}

	// Validate transaction type.
	if transactionType != "withdraw" && transactionType != "topup" {
		return fail(ErrInvalidType)
	}

	// Check whether card exists.
	card, exists := s.cards[cardNumber]
	if !exists {
		return fail(ErrInvalidCard)
	}

	// Check card status.
	if card.IsBlocked {
		return fail(ErrCardBlocked)
	}

	// Verify PIN.
	if !VerifyPIN(pin, card.PINHash) {
		return fail(ErrInvalidPIN)
	}

	// Process withdrawal.
	if transactionType == "withdraw" {
		if card.Balance < amount {
			return fail(ErrInsufficientFunds)
		}

		card.Balance -= amount
	}

	// Process top-up.
	if transactionType == "topup" {
		card.Balance += amount
	}

	// Update card balance.
	s.cards[cardNumber] = card

	// Record successful transaction.
	transaction.Status = "SUCCESS"

	s.transactions[cardNumber] = append(
		s.transactions[cardNumber],
		transaction,
	)

	return transaction, nil
}
