package main

import (
	"fmt"
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestScenario1_BasicPayment(t *testing.T) {
	cli := newClient()
	orderID := uuid.New()
	idemKey := uuid.New()

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  💳  %sСценарий 1: обычная оплата%s      %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Printf("  🔑 Idem. Key:   %s%s%s\n", cyan, idemKey.String(), reset)
	fmt.Println()
	fmt.Printf("  🚀 %sОтправляем запрос на оплату...%s\n", yellow, reset)

	resp, err := post(cli, orderID.String(), idemKey.String())
	if err != nil {
		t.Fatalf("payment request failed: %v", err)
	}

	fmt.Println()
	fmt.Printf("%s┌──────────────────────────────────────┐%s\n", gray, reset)
	fmt.Printf("%s│%s  ✅  %s%sОплата прошла успешно!%s          %s│%s\n", gray, reset, bold, green, reset, gray, reset)
	fmt.Printf("%s├──────────────────────────────────────┤%s\n", gray, reset)
	fmt.Printf("%s│%s  Order ID:      %s%-21s%s%s│%s\n", gray, reset, cyan, resp.OrderID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s│%s  Transaction:   %s%-21s%s%s│%s\n", gray, reset, green, resp.TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s└──────────────────────────────────────┘%s\n", gray, reset)
	fmt.Println()

	if resp.TransactionID == "" {
		t.Error("expected non-empty transaction ID")
	}
	if resp.OrderID != orderID.String() {
		t.Errorf("expected order ID %s, got %s", orderID.String(), resp.OrderID)
	}
}

func TestScenario2_IdempotencyOnRetry(t *testing.T) {
	cli := newClient()
	orderID := uuid.New()
	idemKey := uuid.New()

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  🔁  %sСценарий 2: ретрай после сбоя%s   %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Printf("  🔑 Idem. Key:   %s%s%s\n", cyan, idemKey.String(), reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 1...%s\n", yellow, reset)
	resp1, err := post(cli, orderID.String(), idemKey.String())
	if err != nil {
		t.Fatalf("attempt 1 failed: %v", err)
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, resp1.TransactionID, reset)
	fmt.Println()

	fmt.Printf("  ⚡ %sСимулируем сбой: клиент не получил ответ, ретраим...%s\n", red, reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 2 (тот же Idempotency-Key)...%s\n", yellow, reset)
	resp2, err := post(cli, orderID.String(), idemKey.String())
	if err != nil {
		t.Fatalf("attempt 2 failed: %v", err)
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

	if resp1.TransactionID != resp2.TransactionID {
		t.Errorf("idempotency violated: attempt 1 got %s, attempt 2 got %s",
			resp1.TransactionID, resp2.TransactionID)
	}
}

func TestScenario3_SingleflightOnConcurrent(t *testing.T) {
	cli := newClient()
	orderID := uuid.New()
	idemKey := uuid.New()

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  ⚡  %sСценарий 3: параллельные запросы%s%s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Printf("  🔑 Idem. Key:   %s%s%s\n", cyan, idemKey.String(), reset)
	fmt.Println()
	fmt.Printf("  ⚡ %sОтправляем два запроса одновременно...%s\n", yellow, reset)
	fmt.Println()

	var wg sync.WaitGroup
	results := make([]PayResponse, 2)
	errs := make([]error, 2)

	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = post(cli, orderID.String(), idemKey.String())
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("request %d failed: %v", i+1, err)
		}
	}

	fmt.Printf("  🚀 Запрос 1: %s%s%s\n", cyan, results[0].TransactionID, reset)
	fmt.Printf("  🚀 Запрос 2: %s%s%s\n", cyan, results[1].TransactionID, reset)
	fmt.Println()

	fmt.Printf("%s┌──────────────────────────────────────┐%s\n", gray, reset)
	if results[0].TransactionID == results[1].TransactionID {
		fmt.Printf("%s│%s  ✅  %s%sДублирований нет!%s               %s│%s\n", gray, reset, bold, green, reset, gray, reset)
	} else {
		fmt.Printf("%s│%s  ❌  %s%sДублирование оплаты!%s            %s│%s\n", gray, reset, bold, red, reset, gray, reset)
	}
	fmt.Printf("%s├──────────────────────────────────────┤%s\n", gray, reset)
	fmt.Printf("%s│%s  Запрос 1:   %s%-24s%s%s│%s\n", gray, reset, cyan, results[0].TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s│%s  Запрос 2:   %s%-24s%s%s│%s\n", gray, reset, cyan, results[1].TransactionID[:8]+"...", reset, gray, reset)
	fmt.Printf("%s└──────────────────────────────────────┘%s\n", gray, reset)
	fmt.Println()

	if results[0].TransactionID != results[1].TransactionID {
		t.Errorf("singleflight violated: request 1 got %s, request 2 got %s",
			results[0].TransactionID, results[1].TransactionID)
	}
}

func TestScenario4_SplitPayment(t *testing.T) {
	cli := newClient()
	orderID := uuid.New()
	idemKeyA := uuid.New()
	idemKeyB := uuid.New()

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  💰  %sСценарий 4: частичные оплаты%s    %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()
	fmt.Printf("  📦 Заказ:         %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Printf("  🔑 Ключ (карта):  %s%s%s\n", cyan, idemKeyA.String(), reset)
	fmt.Printf("  🔑 Ключ (счёт):   %s%s%s\n", cyan, idemKeyB.String(), reset)
	fmt.Println()

	fmt.Printf("  🚀 %sОплата с карты клиента...%s\n", yellow, reset)
	respA, err := post(cli, orderID.String(), idemKeyA.String())
	if err != nil {
		t.Fatalf("card payment failed: %v", err)
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, respA.TransactionID, reset)
	fmt.Println()

	fmt.Printf("  🚀 %sОплата со счёта платформы...%s\n", yellow, reset)
	respB, err := post(cli, orderID.String(), idemKeyB.String())
	if err != nil {
		t.Fatalf("account payment failed: %v", err)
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

	if respA.TransactionID == respB.TransactionID {
		t.Errorf("expected different transaction IDs for different idempotency keys, both got %s",
			respA.TransactionID)
	}
}
