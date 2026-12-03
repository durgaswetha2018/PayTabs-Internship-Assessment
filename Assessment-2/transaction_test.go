package main

import "testing"

func createTestStorage(t *testing.T) *Storage {
	t.Helper()

	storage := NewStorage()

	pinHash, err := HashPIN("1234")
	if err != nil {
		t.Fatalf("Failed to hash PIN: %v", err)
	}

	storage.AddCard(Card{
		CardNumber: "4123456789012345",
		HolderName: "John Doe",
		PINHash:    pinHash,
		Balance:    1000,
		IsBlocked:  false,
	})

	return storage
}

func TestSuccessfulTopup(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"4123456789012345", "1234", "topup", 200,
	)

	if err != nil {
		t.Fatalf("Expected successful topup, got: %v", err)
	}

	card, _ := storage.GetCard("4123456789012345")

	if card.Balance != 1200 {
		t.Errorf("Expected balance 1200, got %d", card.Balance)
	}
}

func TestSuccessfulWithdrawal(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"4123456789012345", "1234", "withdraw", 200,
	)

	if err != nil {
		t.Fatalf("Expected successful withdrawal, got: %v", err)
	}

	card, _ := storage.GetCard("4123456789012345")

	if card.Balance != 800 {
		t.Errorf("Expected balance 800, got %d", card.Balance)
	}
}

func TestWrongPIN(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"4123456789012345", "9999", "topup", 100,
	)

	if err != ErrInvalidPIN {
		t.Errorf("Expected invalid PIN error, got: %v", err)
	}
}

func TestInsufficientBalance(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"4123456789012345", "1234", "withdraw", 2000,
	)

	if err != ErrInsufficientFunds {
		t.Errorf("Expected insufficient balance error, got: %v", err)
	}
}

func TestInvalidCard(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"9999999999999999", "1234", "withdraw", 100,
	)

	if err != ErrInvalidCard {
		t.Errorf("Expected invalid card error, got: %v", err)
	}
}

func TestInvalidTransactionType(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"4123456789012345", "1234", "transfer", 100,
	)

	if err != ErrInvalidType {
		t.Errorf("Expected invalid transaction type error, got: %v", err)
	}
}

func TestZeroAmount(t *testing.T) {
	storage := createTestStorage(t)

	_, err := storage.ProcessTransaction(
		"4123456789012345", "1234", "topup", 0,
	)

	if err != ErrInvalidAmount {
		t.Errorf("Expected invalid amount error, got: %v", err)
	}
}

func TestFailedTransactionIsLogged(t *testing.T) {
	storage := createTestStorage(t)

	_, _ = storage.ProcessTransaction(
		"4123456789012345", "9999", "topup", 100,
	)

	history := storage.GetTransactions("4123456789012345")

	if len(history) != 1 {
		t.Fatalf("Expected one logged transaction, got %d", len(history))
	}

	if history[0].Status != "FAILED" {
		t.Errorf("Expected FAILED status, got %s", history[0].Status)
	}
}

func TestSHA256PIN(t *testing.T) {
	hash, err := HashPIN("1234")
	if err != nil {
		t.Fatal(err)
	}

	if len(hash) != 64 {
		t.Errorf("Expected 64-character SHA-256 hash, got %d", len(hash))
	}

	if !VerifyPIN("1234", hash) {
		t.Error("Correct PIN should be verified")
	}

	if VerifyPIN("9999", hash) {
		t.Error("Incorrect PIN should not be verified")
	}
}
