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

func pay(cli *http.Client, orderID string) (PayResponse, error) {
	body, _ := json.Marshal(PayRequest{OrderID: orderID})
	resp, err := cli.Post("http://localhost:8080/pay", "application/json", bytes.NewReader(body))
	if err != nil {
		return PayResponse{}, err
	}
	defer resp.Body.Close()
	var r PayResponse
	return r, json.NewDecoder(resp.Body).Decode(&r)
}

func main() {}
