package usecase

import "context"

type GetDeliveryUseCase struct {
	delivery DeliveryGateway
}

func NewGetDeliveryUseCase(delivery DeliveryGateway) *GetDeliveryUseCase {
	return &GetDeliveryUseCase{
		delivery: delivery,
	}
}

func (uc *GetDeliveryUseCase) Execute(
	ctx context.Context,
	input GetDeliveryInput,
) (GetDeliveryOutput, error) {
	return uc.delivery.GetDelivery(ctx, input)
}
