package main

import "sync"

// Storage manages cards and transactions
type Storage struct {
	mu           sync.RWMutex
	cards        map[string]Card
	transactions map[string][]Transaction
}

// Create a new storage instance
func NewStorage() *Storage {
	return &Storage{
		cards:        make(map[string]Card),
		transactions: make(map[string][]Transaction),
	}
}

// Add a new card
func (s *Storage) AddCard(card Card) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cards[card.CardNumber] = card
}

// Retrieve card details
func (s *Storage) GetCard(cardNumber string) (Card, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	card, exists := s.cards[cardNumber]
	return card, exists
}

// Store transaction history
func (s *Storage) RecordTransaction(tx Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.transactions[tx.CardNumber] = append(
		s.transactions[tx.CardNumber],
		tx,
	)
}

// Retrieve transaction history
func (s *Storage) GetTransactions(cardNumber string) []Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return append([]Transaction(nil), s.transactions[cardNumber]...)
}
