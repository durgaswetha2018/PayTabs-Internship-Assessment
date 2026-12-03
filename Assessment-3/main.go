package main

import (
	"html/template"
	"log"
	"net/http"
	"time"
)

const port = ":8080"

type AdminDashboardData struct {
	Username     string
	Transactions []Transaction
}

type CustomerDashboardData struct {
	Username     string
	Balance      float64
	CardNumber   string
	Transactions []Transaction
}

func renderTemplate(w http.ResponseWriter, filename string, data interface{}) {
	tmpl, err := template.ParseFiles(filename)
	if err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		log.Println("Template error:", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := tmpl.Execute(w, data); err != nil {
		log.Println("Template rendering error:", err)
	}
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	data := AdminDashboardData{
		Username:     "Super Admin",
		Transactions: getAllTransactions(),
	}

	renderTemplate(w, "templates/admin.html", data)
}

func handleAdminTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			ResponseCode: "05",
			Message:      "Method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, APIResponse{
		ResponseCode: "00",
		Message:      "All transactions retrieved",
		Data:         getAllTransactions(),
	})
}

func handleCustomerDashboard(w http.ResponseWriter, r *http.Request) {
	user, authenticated := getAuthenticatedUser(r)
	if !authenticated {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var card Card
	var found bool

	mu.RLock()
	for _, storedCard := range cards {
		if storedCard.CustomerID == user.ID {
			card = storedCard
			found = true
			break
		}
	}
	mu.RUnlock()

	if !found {
		http.Error(w, "Customer card not found", http.StatusNotFound)
		return
	}

	data := CustomerDashboardData{
		Username:     user.Username,
		Balance:      card.Balance,
		CardNumber:   "************" + card.CardLast4,
		Transactions: getCustomerTransactionsByID(user.ID),
	}

	renderTemplate(w, "templates/customer.html", data)
}

func main() {
	initializeStorage()

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))

	mux.HandleFunc("/", handleHome)
	mux.HandleFunc("/login", handleLogin)
	mux.HandleFunc("/logout", handleLogout)

	mux.HandleFunc("/transaction", handleTransaction)
	mux.HandleFunc("/process", handleProcess)

	mux.HandleFunc(
		"/admin/dashboard",
		requireRole("admin", handleAdminDashboard),
	)

	mux.HandleFunc(
		"/admin/transactions",
		requireRole("admin", handleAdminTransactions),
	)

	mux.HandleFunc(
		"/customer/dashboard",
		requireRole("customer", handleCustomerDashboard),
	)

	mux.HandleFunc(
		"/customer/topup",
		requireRole("customer", handleCustomerTopUp),
	)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		mux.ServeHTTP(w, r)
	})

	server := &http.Server{
		Addr:              port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("PayTabs Banking POC running on port 8080")
	log.Fatal(server.ListenAndServe())
}
