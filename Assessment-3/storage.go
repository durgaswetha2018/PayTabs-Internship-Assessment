package main

import (
	"errors"
	"sync"
)

var (
	mu           sync.RWMutex
	cards        = make(map[string]Card)
	customers    = make(map[string]Customer)
	transactions []Transaction
)

func initializeStorage() {
	mu.Lock()
	defer mu.Unlock()

	customers["CUST001"] = Customer{
		ID:       "CUST001",
		Username: "durga",
		Role:     "customer",
	}

	customers["ADMIN001"] = Customer{
		ID:       "ADMIN001",
		Username: "admin",
		Role:     "admin",
	}

	cardNumber := "4123456789012345"
	cardHash := hashCardNumber(cardNumber)

	cards[cardHash] = Card{
		CardNumberHash: cardHash,
		CardLast4:      getLastFourDigits(cardNumber),
		PINHash:        hashPIN("1234"),
		Balance:        10000,
		CustomerID:     "CUST001",
	}
}

func getCard(cardNumber string) (Card, bool) {
	mu.RLock()
	defer mu.RUnlock()

	card, exists := cards[hashCardNumber(cardNumber)]
	return card, exists
}

func updateCardBalance(cardNumber string, newBalance float64) error {
	mu.Lock()
	defer mu.Unlock()

	key := hashCardNumber(cardNumber)
	card, exists := cards[key]

	if !exists {
		return errors.New("invalid card")
	}

	card.Balance = newBalance
	cards[key] = card

	return nil
}

func addTransaction(transaction Transaction) {
	mu.Lock()
	defer mu.Unlock()

	transactions = append(transactions, transaction)
}

func getAllTransactions() []Transaction {
	mu.RLock()
	defer mu.RUnlock()

	result := make([]Transaction, len(transactions))
	copy(result, transactions)

	return result
}

func getCustomerTransactionsByID(customerID string) []Transaction {
	mu.RLock()
	defer mu.RUnlock()

	var result []Transaction

	for _, transaction := range transactions {
		if transaction.CustomerID == customerID {
			result = append(result, transaction)
		}
	}

	return result
}
