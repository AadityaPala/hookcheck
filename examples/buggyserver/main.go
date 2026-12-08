package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// Event holds only the fields we need from the webhook JSON.
type Event struct {
	Event   string `json:"event"`
	Payload struct {
		Payment struct {
			Entity struct {
				ID     string `json:"id"`
				Amount int    `json:"amount"` // in paise
			} `json:"entity"`
		} `json:"payment"`
	} `json:"payload"`
}

var (
	mu      sync.Mutex
	balance int
)

func webhook(w http.ResponseWriter, r *http.Request) {
	var e Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return
	}

	// BUG 1: no signature check.
	// BUG 2: no duplicate check.
	if e.Event == "payment.captured" {
		mu.Lock()
		balance += e.Payload.Payment.Entity.Amount
		mu.Unlock()
		log.Printf("credited %d paise", e.Payload.Payment.Entity.Amount)
	}
	w.WriteHeader(http.StatusOK)
}

func showBalance(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	fmt.Fprintf(w, "%d\n", balance)
}

func main() {
	http.HandleFunc("POST /webhooks", webhook)
	http.HandleFunc("GET /balance", showBalance)
	log.Println("listening on http://localhost:8000")
	log.Fatal(http.ListenAndServe("localhost:8000", nil))
}