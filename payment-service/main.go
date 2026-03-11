package main

import (
	"encoding/json"
	"fmt"
	"golang.org/x/sync/singleflight"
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

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	txID := createPayment(idempotencyKey)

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
	sfGroup      singleflight.Group
)

func createPayment(idempotencyKey string) uuid.UUID {
	mu.Lock()
	if txID, exists := transactions[idempotencyKey]; exists {
		mu.Unlock()
		return txID
	}
	mu.Unlock()

	result, _, _ := sfGroup.Do(idempotencyKey, func() (any, error) {
		// Повторная проверка: пока мы ждали своей очереди в sfGroup,
		// предыдущий вызов мог уже завершиться и записать результат.
		mu.Lock()
		if txID, exists := transactions[idempotencyKey]; exists {
			mu.Unlock()
			return txID, nil
		}
		mu.Unlock()

		// Симулируем процесс оплаты только для новых заказов
		time.Sleep(1 * time.Second)
		fmt.Printf("💸 Обращаемся к платежной системе по заказу %s\n", idempotencyKey)
		txID := uuid.New()

		mu.Lock()
		transactions[idempotencyKey] = txID
		mu.Unlock()

		return txID, nil
	})

	return result.(uuid.UUID)
}
