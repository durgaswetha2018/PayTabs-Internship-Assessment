package main

import (
	"log"
	"net/http"
)

func main() {
	storage := NewStorage()

	// Create SHA-256 hash for demo PIN.
	pinHash, err := HashPIN("1234")
	if err != nil {
		log.Fatal(err)
	}

	// Add PayTabs demo card.
	storage.AddCard(Card{
		CardNumber: "4123456789012345",
		HolderName: "John Doe",
		PINHash:    pinHash,
		Balance:    1000,
		IsBlocked:  false,
	})

	// Register API routes.
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/transaction",
		transactionHandler(storage))

	mux.HandleFunc("GET /api/card/balance/{cardNumber}",
		balanceHandler(storage))

	mux.HandleFunc("GET /api/card/transactions/{cardNumber}",
		historyHandler(storage))

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("PayTabs Banking API is running"))
	})

	log.Println("PayTabs Banking API running on port 8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
