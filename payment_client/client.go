package main

import (
	"bytes"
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

	// --- Сценарий 2: сетевой сбой и ретрай ---

	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  🔁  %sСценарий: сетевой сбой + ретрай%s %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()

	order2ID := uuid.New()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, order2ID.String(), reset)
	fmt.Println()

	pay := func() (PayResponse, error) {
		body2, _ := json.Marshal(PayRequest{OrderID: order2ID.String()})
		resp2, err := cli.Post("http://localhost:8080/pay", "application/json", bytes.NewReader(body2))
		if err != nil {
			return PayResponse{}, err
		}
		defer resp2.Body.Close()
		var r PayResponse
		err = json.NewDecoder(resp2.Body).Decode(&r)
		return r, err
	}

	fmt.Printf("  🚀 %sПопытка 1...%s\n", yellow, reset)
	resp1, err := pay()
	if err != nil {
		fmt.Printf("  ⚡ %sСетевой сбой: %v%s\n", red, err, reset)
		log.Fatal()
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, resp1.TransactionID, reset)
	fmt.Println()

	fmt.Printf("  ⚡ %sСимулируем сбой: клиент не получил ответ, ретраим...%s\n", red, reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 2 (тот же order_id)...%s\n", yellow, reset)
	resp2, err := pay()
	if err != nil {
		fmt.Printf("  ❌ %s%sОшибка: %v%s\n", bold, red, err, reset)
		log.Fatal()
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, resp2.TransactionID, reset)
	fmt.Println()

	fmt.Printf("%s┌──────────────────────────────────────┐%s\n", gray, reset)
	fmt.Printf("%s│%s  Попытка 1:  %s%-24s%s%s│%s\n", gray, reset, cyan, resp1.TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s│%s  Попытка 2:  %s%-24s%s%s│%s\n", gray, reset, cyan, resp2.TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s├──────────────────────────────────────┤%s\n", gray, reset)
	if resp1.TransactionID == resp2.TransactionID {
		fmt.Printf("%s│%s  ✅  %s%sИдемпотентность соблюдена!%s      %s│%s\n", gray, reset, bold, green, reset, gray, reset)
	} else {
		fmt.Printf("%s│%s  ❌  %s%sИдемпотентность нарушена!%s       %s│%s\n", gray, reset, bold, red, reset, gray, reset)
	}
	fmt.Printf("%s└──────────────────────────────────────┘%s\n", gray, reset)
	fmt.Println()

	// --- Сценарий 3: параллельные запросы ---

	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  ⚡  %sСценарий: два запроса сразу%s      %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()

	order3ID := uuid.New()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, order3ID.String(), reset)
	fmt.Println()
	fmt.Printf("  ⚡ %sОтправляем два запроса одновременно...%s\n", yellow, reset)
	fmt.Println()

	var wg sync.WaitGroup
	concResults := make([]PayResponse, 2)
	concErrs := make([]error, 2)

	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			b, _ := json.Marshal(PayRequest{OrderID: order3ID.String()})
			r, err := cli.Post("http://localhost:8080/pay", "application/json", bytes.NewReader(b))
			if err != nil {
				concErrs[idx] = err
				return
			}
			defer r.Body.Close()
			json.NewDecoder(r.Body).Decode(&concResults[idx]) //nolint
		}(i)
	}
	wg.Wait()

	for i, err := range concErrs {
		if err != nil {
			fmt.Printf("  ❌ %s%sОшибка запроса %d: %v%s\n", bold, red, i+1, err, reset)
			log.Fatal()
		}
	}

	fmt.Printf("  🚀 Запрос 1: %s%s%s\n", cyan, concResults[0].TransactionID, reset)
	fmt.Printf("  🚀 Запрос 2: %s%s%s\n", cyan, concResults[1].TransactionID, reset)
	fmt.Println()

	fmt.Printf("%s┌──────────────────────────────────────┐%s\n", gray, reset)
	if concResults[0].TransactionID == concResults[1].TransactionID {
		fmt.Printf("%s│%s  ✅  %s%sДублирований нет!%s               %s│%s\n", gray, reset, bold, green, reset, gray, reset)
	} else {
		fmt.Printf("%s│%s  ❌  %s%sДублирование оплаты!%s            %s│%s\n", gray, reset, bold, red, reset, gray, reset)
	}
	fmt.Printf("%s├──────────────────────────────────────┤%s\n", gray, reset)
	fmt.Printf("%s│%s  Запрос 1:   %s%-24s%s%s│%s\n", gray, reset, cyan, concResults[0].TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s│%s  Запрос 2:   %s%-24s%s%s│%s\n", gray, reset, cyan, concResults[1].TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s└──────────────────────────────────────┘%s\n", gray, reset)
	fmt.Println()
}
