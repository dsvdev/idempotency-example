package main

import (
	"bytes"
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

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	gray   = "\033[90m"
	cyan   = "\033[36m"
	green  = "\033[32m"
	yellow = "\033[33m"
	red    = "\033[31m"
)

func main() {
	cli := &http.Client{
		Timeout: 2 * time.Second,
	}

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  💳  %sМок-сервис оплаты — демо%s        %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()

	fmt.Printf("  🔧 %sГенерируем номер заказа...%s\n", gray, reset)

	orderID := uuid.New()

	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Println()
	fmt.Printf("  🚀 %sОтправляем запрос на оплату...%s\n", yellow, reset)

	body, _ := json.Marshal(PayRequest{OrderID: orderID.String()})

	resp, err := cli.Post("http://localhost:8080/pay", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Printf("  ❌ %s%sОшибка: %v%s\n", bold, red, err, reset)
		log.Fatal()
	}
	defer resp.Body.Close()

	var payResp PayResponse
	if err := json.NewDecoder(resp.Body).Decode(&payResp); err != nil {
		fmt.Printf("  ❌ %s%sОшибка декодирования: %v%s\n", bold, red, err, reset)
		log.Fatal()
	}

	fmt.Println()
	fmt.Printf("%s┌──────────────────────────────────────┐%s\n", gray, reset)
	fmt.Printf("%s│%s  ✅  %s%sОплата прошла успешно!%s          %s│%s\n", gray, reset, bold, green, reset, gray, reset)
	fmt.Printf("%s├──────────────────────────────────────┤%s\n", gray, reset)
	fmt.Printf("%s│%s  Order ID:      %s%-21s%s%s│%s\n", gray, reset, cyan, payResp.OrderID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s│%s  Transaction:   %s%-21s%s%s│%s\n", gray, reset, green, payResp.TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s└──────────────────────────────────────┘%s\n", gray, reset)
	fmt.Println()
}
