package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

type TransactionRequest struct {
	CardNumber string `json:"cardNumber"`
	PIN        string `json:"pin"`
	Type       string `json:"type"`
	Amount     int64  `json:"amount"`
}

type APIResponse struct {
	Status   string `json:"status"`
	RespCode string `json:"respCode"`
	Message  string `json:"message,omitempty"`
	Balance  *int64 `json:"balance,omitempty"`
}

type TransactionHistoryItem struct {
	TransactionID string `json:"transactionId"`
	CardNumber    string `json:"cardNumber"`
	Type          string `json:"type"`
	Amount        int64  `json:"amount"`
	Status        string `json:"status"`
	Timestamp     string `json:"timestamp"`
}

func sendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// POST /api/transaction
func transactionHandler(storage *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var req TransactionRequest

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			sendJSON(w, http.StatusBadRequest, APIResponse{
				Status:   "FAILED",
				RespCode: "06",
				Message:  "Invalid request format",
			})
			return
		}

		transaction, err := storage.ProcessTransaction(
			req.CardNumber,
			req.PIN,
			req.Type,
			req.Amount,
		)

		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidCard):
				sendJSON(w, http.StatusNotFound, APIResponse{
					Status:   "FAILED",
					RespCode: "05",
					Message:  "Invalid card",
				})

			case errors.Is(err, ErrCardBlocked):
				sendJSON(w, http.StatusForbidden, APIResponse{
					Status:   "FAILED",
					RespCode: "05",
					Message:  "Invalid card",
				})

			case errors.Is(err, ErrInvalidPIN):
				sendJSON(w, http.StatusUnauthorized, APIResponse{
					Status:   "FAILED",
					RespCode: "06",
					Message:  "Invalid PIN",
				})

			case errors.Is(err, ErrInsufficientFunds):
				sendJSON(w, http.StatusConflict, APIResponse{
					Status:   "FAILED",
					RespCode: "99",
					Message:  "Insufficient balance",
				})

			default:
				sendJSON(w, http.StatusBadRequest, APIResponse{
					Status:   "FAILED",
					RespCode: "06",
					Message:  err.Error(),
				})
			}

			return
		}

		// Read the updated balance.
		card, exists := storage.GetCard(req.CardNumber)
		if !exists {
			sendJSON(w, http.StatusInternalServerError, APIResponse{
				Status:   "FAILED",
				RespCode: "06",
				Message:  "Unable to retrieve balance",
			})
			return
		}

		_ = transaction

		sendJSON(w, http.StatusOK, APIResponse{
			Status:   "SUCCESS",
			RespCode: "00",
			Balance:  &card.Balance,
		})
	}
}

// GET /api/card/balance/{cardNumber}
func balanceHandler(storage *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		cardNumber := r.PathValue("cardNumber")

		card, exists := storage.GetCard(cardNumber)
		if !exists {
			sendJSON(w, http.StatusNotFound, APIResponse{
				Status:   "FAILED",
				RespCode: "05",
				Message:  "Invalid card",
			})
			return
		}

		sendJSON(w, http.StatusOK, APIResponse{
			Status:   "SUCCESS",
			RespCode: "00",
			Balance:  &card.Balance,
		})
	}
}

// GET /api/card/transactions/{cardNumber}
func historyHandler(storage *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		cardNumber := r.PathValue("cardNumber")

		_, exists := storage.GetCard(cardNumber)
		if !exists {
			sendJSON(w, http.StatusNotFound, APIResponse{
				Status:   "FAILED",
				RespCode: "05",
				Message:  "Invalid card",
			})
			return
		}

		transactions := storage.GetTransactions(cardNumber)

		history := make([]TransactionHistoryItem, 0, len(transactions))

		for _, transaction := range transactions {
			history = append(history, TransactionHistoryItem{
				TransactionID: transaction.ID,
				CardNumber:    transaction.CardNumber,
				Type:          transaction.Type,
				Amount:        transaction.Amount,
				Status:        transaction.Status,
				Timestamp:     transaction.CreatedAt.Format("2006-01-02T15:04:05Z"),
			})
		}

		sendJSON(w, http.StatusOK, map[string]interface{}{
			"status":       "SUCCESS",
			"respCode":     "00",
			"transactions": history,
		})
	}
}
