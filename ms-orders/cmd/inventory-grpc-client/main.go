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

	inventoryClient, err := infra.NewInventoryGRPCClient(
		cfg.InventoryGRPCAddress,
	)
	if err != nil {
		log.Fatalf("initialize inventory client: %v", err)
	}
	defer inventoryClient.Close()

	reserveStockUseCase := usecase.NewReserveStockUseCase(
		inventoryClient,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	orderID := "order-validation-001"

	output, err := reserveStockUseCase.Execute(
		ctx,
		usecase.ReserveStockInput{
			OrderID: orderID,
			Items: []usecase.StockItem{
				{ProductID: "product-001", Quantity: 2},
				{ProductID: "product-002", Quantity: 1},
			},
		},
	)
	if err != nil {
		log.Fatalf("reserve stock: %v", err)
	}

	log.Printf(
		"Reserve result | ReservationID: %s | Reserved: %t",
		output.ReservationID,
		output.Reserved,
	)

	released, err := inventoryClient.ReleaseStock(
		ctx,
		output.ReservationID,
		orderID,
	)
	if err != nil {
		log.Fatalf("release stock: %v", err)
	}

	log.Printf("Release result | Released: %t", released)
}
