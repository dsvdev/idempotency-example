package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type PayRequest struct {
	OrderID string `json:"order_id"`
}

type PayResponse struct {
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
}

func handlePayment(w http.ResponseWriter, r *http.Request) {
	var req PayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OrderID == "" {
		http.Error(w, "order_id is required", http.StatusBadRequest)
		return
	}

	// Симулируем процесс оплаты
	time.Sleep(1 * time.Second)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(PayResponse{
		OrderID:       req.OrderID,
		TransactionID: uuid.New().String(),
	})
}

func main() {
	http.HandleFunc("/pay", handlePayment)
	fmt.Println("Payment service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
