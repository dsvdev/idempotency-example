package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

type PayRequest struct {
	OrderID string `json:"order_id"`
}

type PayResponse struct {
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
}

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	gray   = "\033[90m"
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
)

func newClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Second}
}

func post(cli *http.Client, orderID, idempotencyKey string) (PayResponse, error) {
	body, _ := json.Marshal(PayRequest{OrderID: orderID})
	req, _ := http.NewRequest(http.MethodPost, "http://localhost:8080/pay", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idempotencyKey)
	resp, err := cli.Do(req)
	if err != nil {
		return PayResponse{}, err
	}
	defer resp.Body.Close()
	var r PayResponse
	return r, json.NewDecoder(resp.Body).Decode(&r)
}

func main() {}
