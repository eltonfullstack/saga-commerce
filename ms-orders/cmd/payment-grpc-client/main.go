package main

import (
	"context"
	"log"
	"time"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/config"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/infra"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
)

func main() {
	cfg := config.Load()

	paymentClient, err := infra.NewPaymentGRPCClient(
		cfg.PaymentGRPCAddress,
	)
	if err != nil {
		log.Fatalf("initialize payment client: %v", err)
	}
	defer paymentClient.Close()

	createPaymentUseCase := usecase.NewCreatePaymentUseCase(
		paymentClient,
	)

	cancelPaymentUseCase := usecase.NewCancelPaymentUseCase(
		paymentClient,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	orderID := "order-payment-validation-001"

	// Create payment
	payment, err := createPaymentUseCase.Execute(
		ctx,
		usecase.CreatePaymentInput{
			OrderID:     orderID,
			AmountMinor: 15075,
			Currency:    "BRL",
		},
	)
	if err != nil {
		log.Fatalf("create payment: %v", err)
	}

	log.Printf(
		"Create payment result | PaymentID: %s | Status: %s",
		payment.PaymentID,
		payment.Status,
	)

	// Cancel payment
	canceled, err := cancelPaymentUseCase.Execute(
		ctx,
		usecase.CancelPaymentInput{
			PaymentID: payment.PaymentID,
			Reason:    "validation",
		},
	)
	if err != nil {
		log.Fatalf("cancel payment: %v", err)
	}

	log.Printf(
		"Cancel payment result | Canceled: %t",
		canceled,
	)
}
