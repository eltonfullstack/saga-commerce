package usecase

import "context"

type StockItem struct {
	ProductID string
	Quantity  int32
}

type ReserveStockInput struct {
	OrderID string
	Items   []StockItem
}

type ReserveStockOutput struct {
	ReservationID string
	Reserved      bool
}

type InventoryGateway interface {
	ReserveStock(
		ctx context.Context,
		input ReserveStockInput,
	) (ReserveStockOutput, error)

	ReleaseStock(
		ctx context.Context,
		reservationID string,
		OrderID string,
	) (bool, error)
}
