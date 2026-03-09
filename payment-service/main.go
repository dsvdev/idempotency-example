package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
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

	txID := createPayment(req.OrderID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(PayResponse{
		OrderID:       req.OrderID,
		TransactionID: txID.String(),
	})
}

func main() {
	http.HandleFunc("/pay", handlePayment)
	fmt.Println("Payment service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

var (
	mu           sync.Mutex
	transactions = make(map[string]uuid.UUID) // orderID -> transactionID
)

func createPayment(orderID string) uuid.UUID {
	mu.Lock()
	txID, exists := transactions[orderID]
	mu.Unlock()

	if !exists {
		// Симулируем процесс оплаты только для новых заказов
		time.Sleep(1 * time.Second)
		fmt.Printf("💸 Обращаемся к платежной системе по заказу %s\n", orderID)
		txID = uuid.New()

		// Перепроверяем - не совершена ли оплата другим запросом
		mu.Lock()
		_, exists := transactions[orderID]
		if !exists {
			transactions[orderID] = txID
		}
		mu.Unlock()
	}

	return transactions[orderID]
}
