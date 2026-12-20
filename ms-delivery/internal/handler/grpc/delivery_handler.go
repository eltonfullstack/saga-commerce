package handler

import (
	"context"
	"log"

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

	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	if req.RecipientName == "" {
		return nil, status.Error(codes.InvalidArgument, "recipient_name is required")
	}

	if req.Address == "" {
		return nil, status.Error(codes.InvalidArgument, "address is required")
	}

	if req.City == "" {
		return nil, status.Error(codes.InvalidArgument, "city is required")
	}

	if req.State == "" {
		return nil, status.Error(codes.InvalidArgument, "state is required")
	}

	if req.PostalCode == "" {
		return nil, status.Error(codes.InvalidArgument, "postal_code is required")
	}

	deliveryID := "delivery-" + req.OrderId

	log.Printf(
		"[Delivery] Creating delivery | Order: %s | Recipient: %s",
		req.OrderId,
		req.RecipientName,
	)

	return &deliveryv1.CreateDeliveryResponse{
		DeliveryId: deliveryID,
		Status:     "CREATED",
	}, nil
}

func (h *DeliveryHandler) GetDelivery(
	ctx context.Context,
	req *deliveryv1.GetDeliveryRequest,
) (*deliveryv1.GetDeliveryResponse, error) {

	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if req.DeliveryId == "" {
		return nil, status.Error(codes.InvalidArgument, "delivery_id is required")
	}

	log.Printf(
		"[Delivery] Getting delivery | DeliveryID: %s",
		req.DeliveryId,
	)

	return &deliveryv1.GetDeliveryResponse{
		DeliveryId: req.DeliveryId,
		OrderId:    "order-demo-001",
		Status:     "CREATED",
	}, nil
}
