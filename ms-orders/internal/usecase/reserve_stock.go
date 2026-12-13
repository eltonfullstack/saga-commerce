package usecase

import "context"

type ReserveStockUseCase struct {
	inventory InventoryGateway
}

func NewReserveStockUseCase(
	inventory InventoryGateway,
) *ReserveStockUseCase {
	return &ReserveStockUseCase{
		inventory: inventory,
	}
}

func (uc *ReserveStockUseCase) Execute(
	ctx context.Context,
	input ReserveStockInput,
) (ReserveStockOutput, error) {
	return uc.inventory.ReserveStock(ctx, input)
}
