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
	err = json.NewDecoder(resp.Body).Decode(&r)
	return r, err
}

func main() {
	cli := &http.Client{
		Timeout: 2 * time.Second,
	}

	// --- Сценарий 1: обычная оплата ---

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  💳  %sМок-сервис оплаты — демо%s        %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()

	fmt.Printf("  🔧 %sГенерируем номер заказа...%s\n", gray, reset)

	orderID := uuid.New()
	idemKey1 := uuid.New()

	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Printf("  🔑 Idem. Key:   %s%s%s\n", cyan, idemKey1.String(), reset)
	fmt.Println()
	fmt.Printf("  🚀 %sОтправляем запрос на оплату...%s\n", yellow, reset)

	payResp, err := post(cli, orderID.String(), idemKey1.String())
	if err != nil {
		fmt.Printf("  ❌ %s%sОшибка: %v%s\n", bold, red, err, reset)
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
	idemKey2 := uuid.New()

	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, order2ID.String(), reset)
	fmt.Printf("  🔑 Idem. Key:   %s%s%s\n", cyan, idemKey2.String(), reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 1...%s\n", yellow, reset)
	resp1, err := post(cli, order2ID.String(), idemKey2.String())
	if err != nil {
		fmt.Printf("  ⚡ %sСетевой сбой: %v%s\n", red, err, reset)
		log.Fatal()
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, resp1.TransactionID, reset)
	fmt.Println()

	fmt.Printf("  ⚡ %sСимулируем сбой: клиент не получил ответ, ретраим...%s\n", red, reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 2 (тот же Idempotency-Key)...%s\n", yellow, reset)
	resp2, err := post(cli, order2ID.String(), idemKey2.String())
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
	fmt.Printf("%s║%s  ⚡  %sСценарий: два запроса сразу%s     %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()

	order3ID := uuid.New()
	idemKey3 := uuid.New()

	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, order3ID.String(), reset)
	fmt.Printf("  🔑 Idem. Key:   %s%s%s\n", cyan, idemKey3.String(), reset)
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
			concResults[idx], concErrs[idx] = post(cli, order3ID.String(), idemKey3.String())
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

	// --- Сценарий 4: разные ключи — разные транзакции ---

	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  💰  %sСценарий: частичные оплаты%s      %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()

	order4ID := uuid.New()
	idemKey4a := uuid.New() // оплата с карты клиента
	idemKey4b := uuid.New() // оплата со счёта платформы

	fmt.Printf("  📦 Заказ:         %s%s%s\n", cyan, order4ID.String(), reset)
	fmt.Printf("  🔑 Ключ (карта):  %s%s%s\n", cyan, idemKey4a.String(), reset)
	fmt.Printf("  🔑 Ключ (счёт):   %s%s%s\n", cyan, idemKey4b.String(), reset)
	fmt.Println()

	fmt.Printf("  🚀 %sОплата с карты клиента...%s\n", yellow, reset)
	respA, err := post(cli, order4ID.String(), idemKey4a.String())
	if err != nil {
		fmt.Printf("  ❌ %s%sОшибка: %v%s\n", bold, red, err, reset)
		log.Fatal()
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, respA.TransactionID, reset)
	fmt.Println()

	fmt.Printf("  🚀 %sОплата со счёта платформы...%s\n", yellow, reset)
	respB, err := post(cli, order4ID.String(), idemKey4b.String())
	if err != nil {
		fmt.Printf("  ❌ %s%sОшибка: %v%s\n", bold, red, err, reset)
		log.Fatal()
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, respB.TransactionID, reset)
	fmt.Println()

	fmt.Printf("%s┌──────────────────────────────────────┐%s\n", gray, reset)
	if respA.TransactionID != respB.TransactionID {
		fmt.Printf("%s│%s  ✅  %s%sДве разные транзакции!%s          %s│%s\n", gray, reset, bold, green, reset, gray, reset)
	} else {
		fmt.Printf("%s│%s  ❌  %s%sТранзакции совпали!%s             %s│%s\n", gray, reset, bold, red, reset, gray, reset)
	}
	fmt.Printf("%s├──────────────────────────────────────┤%s\n", gray, reset)
	fmt.Printf("%s│%s  Карта:      %s%-24s%s%s│%s\n", gray, reset, cyan, respA.TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s│%s  Счёт:       %s%-24s%s%s│%s\n", gray, reset, cyan, respB.TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s└──────────────────────────────────────┘%s\n", gray, reset)
	fmt.Println()
}
