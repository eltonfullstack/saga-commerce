package handler

import (
	"context"

	deliveryv1 "github.com/eltonfullstack/saga-commerce/ms-delivery/gen/delivery/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DeliveryHandler struct {
	deliveryv1.UnimplementedDeliveryServiceServer
}

func NewDeliveryHandler() *DeliveryHandler {
	return &DeliveryHandler{}
}

func (h *DeliveryHandler) CreateDelivery(
	ctx context.Context,
	req *deliveryv1.CreateDeliveryRequest,
) (*deliveryv1.CreateDeliveryResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"Create delivery not implemented",
	)
}

func (h *DeliveryHandler) GetDelivery(
	ctx context.Context,
	req *deliveryv1.GetDeliveryRequest,
) (*deliveryv1.GetDeliveryResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"Get delivery not implemented",
	)
}
