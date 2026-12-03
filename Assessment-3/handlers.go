package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// handleTransaction handles System 1 requests.
func handleTransaction(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			ResponseCode: "405",
			Message:      "Method not allowed",
		})
		return
	}

	var req TransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			ResponseCode: "400",
			Message:      "Invalid JSON request",
		})
		return
	}

	transaction := routeTransaction(req)

	writeTransactionResponse(w, transaction)
}

// handleProcess handles System 2 requests.
func handleProcess(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			ResponseCode: "405",
			Message:      "Method not allowed",
		})
		return
	}

	var req TransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			ResponseCode: "400",
			Message:      "Invalid JSON request",
		})
		return
	}

	transaction := processBankingTransaction(req)

	writeTransactionResponse(w, transaction)
}

// writeTransactionResponse sends transaction results.
func writeTransactionResponse(w http.ResponseWriter, transaction Transaction) {

	code := "00"
	if transaction.Status != "SUCCESS" {
		code = "05"
	}

	writeJSON(w, http.StatusOK, APIResponse{
		ResponseCode: code,
		Message:      transaction.Message,
		Data:         transaction,
	})
}

// writeJSON sends a JSON response.
func writeJSON(w http.ResponseWriter, status int, response APIResponse) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(response)
}

// handleCustomerTopUp allows a customer to top up only their own card.
func handleCustomerTopUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			ResponseCode: "05",
			Message:      "Method not allowed",
		})
		return
	}

	user, authenticated := getAuthenticatedUser(r)
	if !authenticated || user.Role != "customer" {
		writeJSON(w, http.StatusUnauthorized, APIResponse{
			ResponseCode: "05",
			Message:      "Customer authentication required",
		})
		return
	}

	var req TransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			ResponseCode: "05",
			Message:      "Invalid request data",
		})
		return
	}

	if strings.ToLower(strings.TrimSpace(req.Type)) != "topup" {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			ResponseCode: "05",
			Message:      "Customers can only perform top-ups",
		})
		return
	}

	card, exists := getCard(req.CardNumber)
	if !exists || card.CustomerID != user.ID {
		writeJSON(w, http.StatusForbidden, APIResponse{
			ResponseCode: "05",
			Message:      "You are not authorized to use this card",
		})
		return
	}

	req.Type = "topup"
	transaction := routeTransaction(req)
	writeTransactionResponse(w, transaction)
}
