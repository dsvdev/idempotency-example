package main

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestScenario1_BasicPayment(t *testing.T) {
	cli := newClient()
	orderID := uuid.New()

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  💳  %sСценарий 1: обычная оплата%s      %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Println()
	fmt.Printf("  🚀 %sОтправляем запрос на оплату...%s\n", yellow, reset)

	resp, err := pay(cli, orderID.String())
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

	fmt.Println()
	fmt.Printf("%s╔══════════════════════════════════════╗%s\n", gray, reset)
	fmt.Printf("%s║%s  🔁  %sСценарий 2: ретрай после сбоя%s   %s║%s\n", gray, reset, bold, reset, gray, reset)
	fmt.Printf("%s╚══════════════════════════════════════╝%s\n", gray, reset)
	fmt.Println()
	fmt.Printf("  📦 Заказ:       %s%s%s\n", cyan, orderID.String(), reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 1...%s\n", yellow, reset)
	resp1, err := pay(cli, orderID.String())
	if err != nil {
		t.Fatalf("attempt 1 failed: %v", err)
	}
	fmt.Printf("  ✅ Transaction: %s%s%s\n", green, resp1.TransactionID, reset)
	fmt.Println()

	fmt.Printf("  ⚡ %sСимулируем сбой: клиент не получил ответ, ретраим...%s\n", red, reset)
	fmt.Println()

	fmt.Printf("  🚀 %sПопытка 2 (тот же order_id)...%s\n", yellow, reset)
	resp2, err := pay(cli, orderID.String())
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
