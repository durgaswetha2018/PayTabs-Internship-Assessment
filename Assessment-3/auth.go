package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Session struct {
	User      Customer
	ExpiresAt time.Time
}

var (
	sessionMu sync.RWMutex
	sessions  = make(map[string]Session)
)

// Hash demo login passwords.
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

// Verify login credentials.
func authenticateUser(username, password string) (Customer, bool) {

	accounts := map[string]struct {
		User         Customer
		PasswordHash string
	}{
		"admin": {
			User: Customer{
				ID:       "ADMIN001",
				Username: "admin",
				Role:     "admin",
			},
			PasswordHash: hashPassword("admin123"),
		},
		"durga": {
			User: Customer{
				ID:       "CUST001",
				Username: "durga",
				Role:     "customer",
			},
			PasswordHash: hashPassword("durga123"),
		},
	}

	account, exists := accounts[username]
	if !exists {
		return Customer{}, false
	}

	inputHash := hashPassword(password)

	if subtle.ConstantTimeCompare(
		[]byte(inputHash),
		[]byte(account.PasswordHash),
	) != 1 {
		return Customer{}, false
	}

	return account.User, true
}

// Generate a secure random session token.
func createSession(user Customer) (string, error) {

	tokenBytes := make([]byte, 32)

	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	token := hex.EncodeToString(tokenBytes)

	sessionMu.Lock()
	sessions[token] = Session{
		User:      user,
		ExpiresAt: time.Now().Add(30 * time.Minute),
	}
	sessionMu.Unlock()

	return token, nil
}

// Get the authenticated user from the session cookie.
func getAuthenticatedUser(r *http.Request) (Customer, bool) {

	cookie, err := r.Cookie("paytabs_session")
	if err != nil {
		return Customer{}, false
	}

	sessionMu.RLock()
	session, exists := sessions[cookie.Value]
	sessionMu.RUnlock()

	if !exists || time.Now().After(session.ExpiresAt) {
		return Customer{}, false
	}

	return session.User, true
}

// Handle login requests.
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderTemplate(w, "templates/login.html", nil)
		return
	}

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			ResponseCode: "405",
			Message:      "Method not allowed",
		})
		return
	}

	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, APIResponse{
			ResponseCode: "400",
			Message:      "Invalid request",
		})
		return
	}

	user, valid := authenticateUser(req.Username, req.Password)

	if !valid {
		writeJSON(w, http.StatusUnauthorized, APIResponse{
			ResponseCode: "401",
			Message:      "Invalid username or password",
		})
		return
	}

	token, err := createSession(user)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, APIResponse{
			ResponseCode: "500",
			Message:      "Could not create session",
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "paytabs_session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   1800,
	})

	writeJSON(w, http.StatusOK, APIResponse{
		ResponseCode: "00",
		Message:      "Login successful",
		Data:         user,
	})
}

// Handle logout requests.
func handleLogout(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			ResponseCode: "405",
			Message:      "Method not allowed",
		})
		return
	}

	cookie, err := r.Cookie("paytabs_session")
	if err == nil {
		sessionMu.Lock()
		delete(sessions, cookie.Value)
		sessionMu.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "paytabs_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})

	writeJSON(w, http.StatusOK, APIResponse{
		ResponseCode: "00",
		Message:      "Logged out successfully",
	})
}

// Check whether the logged-in user has the required role.
func requireRole(role string, next http.HandlerFunc) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		user, authenticated := getAuthenticatedUser(r)

		if !authenticated {
			writeJSON(w, http.StatusUnauthorized, APIResponse{
				ResponseCode: "401",
				Message:      "Please login first",
			})
			return
		}

		if user.Role != role {
			writeJSON(w, http.StatusForbidden, APIResponse{
				ResponseCode: "403",
				Message:      "Access denied",
			})
			return
		}

		next(w, r)
	}
}
