package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type PayRequest struct {
	OrderID string `json:"order_id"`
}

type PayResponse struct {
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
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
