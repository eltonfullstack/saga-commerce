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

	deliveryClient, err := infra.NewDeliveryGRPCClient(
		cfg.DeliveryGRPCAddress,
	)
	if err != nil {
		log.Fatalf("initialize delivery client: %v", err)
	}
	defer deliveryClient.Close()

	createDeliveryUseCase := usecase.NewCreateDeliveryUseCase(
		deliveryClient,
	)

	getDeliveryUseCase := usecase.NewGetDeliveryUseCase(
		deliveryClient,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	createOutput, err := createDeliveryUseCase.Execute(
		ctx,
		usecase.CreateDeliveryInput{
			OrderID:       "order-validation-001",
			RecipientName: "Test Recipient",
			Address:       "Av. Paulista, 1000",
			City:          "São Paulo",
			State:         "SP",
			PostalCode:    "01310-100",
		},
	)
	if err != nil {
		log.Fatalf("create delivery: %v", err)
	}

	log.Printf(
		"Create delivery result | DeliveryID: %s | Status: %s",
		createOutput.DeliveryID,
		createOutput.Status,
	)

	getOutput, err := getDeliveryUseCase.Execute(
		ctx,
		usecase.GetDeliveryInput{
			DeliveryID: createOutput.DeliveryID,
		},
	)
	if err != nil {
		log.Fatalf("get delivery: %v", err)
	}

	log.Printf(
		"Get delivery result | DeliveryID: %s | OrderID: %s | Status: %s",
		getOutput.DeliveryID,
		getOutput.OrderID,
		getOutput.Status,
	)
}
