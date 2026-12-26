package handler

import (
	"context"
	"errors"
	"log"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderHandler struct {
	orderv1.UnimplementedOrderServiceServer

	reserveStockUseCase   *usecase.ReserveStockUseCase
	createPaymentUseCase  *usecase.CreatePaymentUseCase
	cancelPaymentUseCase  *usecase.CancelPaymentUseCase
	createDeliveryUseCase *usecase.CreateDeliveryUseCase
	getDeliveryUseCase    *usecase.GetDeliveryUseCase
	createOrderUseCase    *usecase.CreateOrderUseCase
	getOrderUseCase       *usecase.GetOrderUseCase
	updateOrderUseCase    *usecase.UpdateOrderUseCase
}

func NewOrderHandler(
	reserveStockUseCase *usecase.ReserveStockUseCase,
	createPaymentUseCase *usecase.CreatePaymentUseCase,
	cancelPaymentUseCase *usecase.CancelPaymentUseCase,
	createDeliveryUseCase *usecase.CreateDeliveryUseCase,
	getDeliveryUseCase *usecase.GetDeliveryUseCase,
	createOrderUseCase *usecase.CreateOrderUseCase,
	getOrderUseCase *usecase.GetOrderUseCase,
	updateOrderUseCase *usecase.UpdateOrderUseCase,
) *OrderHandler {
	return &OrderHandler{
		reserveStockUseCase:   reserveStockUseCase,
		createPaymentUseCase:  createPaymentUseCase,
		cancelPaymentUseCase:  cancelPaymentUseCase,
		createDeliveryUseCase: createDeliveryUseCase,
		getDeliveryUseCase:    getDeliveryUseCase,
		createOrderUseCase:    createOrderUseCase,
		getOrderUseCase:       getOrderUseCase,
		updateOrderUseCase:    updateOrderUseCase,
	}
}

func (h *OrderHandler) CreateOrder(
	ctx context.Context,
	req *orderv1.CreateOrderRequest,
) (*orderv1.CreateOrderResponse, error) {

	if req.GetCustomerId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"customer_id is required",
		)
	}

	if len(req.GetItems()) == 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"order must have at least one item",
		)
	}

	items := make([]usecase.CreateOrderItemInput, 0, len(req.GetItems()))

	for _, item := range req.GetItems() {
		if item.GetProductId() == "" {
			return nil, status.Error(
				codes.InvalidArgument,
				"product_id is required",
			)
		}

		if item.GetQuantity() <= 0 {
			return nil, status.Error(
				codes.InvalidArgument,
				"quantity must be greater than zero",
			)
		}

		items = append(items, usecase.CreateOrderItemInput{
			ProductID: item.GetProductId(),
			Quantity:  item.GetQuantity(),
		})
	}

	order, err := h.createOrderUseCase.Execute(
		ctx,
		req.GetCustomerId(),
		items,
	)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCreateOrderInput) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		log.Printf("CreateOrder: %v", err)
		return nil, status.Error(codes.Internal, "internal server error")
	}

	return &orderv1.CreateOrderResponse{
		OrderId: order.ID().String(),
		Status:  string(order.Status()),
	}, nil
}

func (h *OrderHandler) GetOrder(
	ctx context.Context,
	req *orderv1.GetOrderRequest,
) (*orderv1.GetOrderResponse, error) {

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order_id is required",
		)
	}

	order, err := h.getOrderUseCase.Execute(
		ctx,
		req.GetOrderId(),
	)
	if err != nil {
		return nil, MapError(err)
	}

	items := make([]*orderv1.OrderItem, 0, len(order.Items()))

	for _, item := range order.Items() {
		items = append(items, &orderv1.OrderItem{
			ProductId: item.ProductID().String(),
			Quantity:  int32(item.Quantity().Value()),
		})
	}

	return &orderv1.GetOrderResponse{
		OrderId:    order.ID().String(),
		CustomerId: order.CustomerID().String(),
		Status:     string(order.Status()),
		Items:      items,
	}, nil
}

func (h *OrderHandler) ConfirmOrder(
	ctx context.Context,
	req *orderv1.UpdateOrderRequest,
) (*orderv1.UpdateOrderResponse, error) {

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order_id is required",
		)
	}

	err := h.updateOrderUseCase.Confirm(
		ctx,
		req.GetOrderId(),
	)
	if err != nil {
		return nil, MapError(err)
	}

	return &orderv1.UpdateOrderResponse{
		OrderId: req.GetOrderId(),
		Status:  "CONFIRMED",
	}, nil
}

func (h *OrderHandler) CancelOrder(
	ctx context.Context,
	req *orderv1.UpdateOrderRequest,
) (*orderv1.UpdateOrderResponse, error) {

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order_id is required",
		)
	}

	err := h.updateOrderUseCase.Cancel(
		ctx,
		req.GetOrderId(),
	)
	if err != nil {
		return nil, MapError(err)
	}

	return &orderv1.UpdateOrderResponse{
		OrderId: req.GetOrderId(),
		Status:  "CANCELED",
	}, nil
}

func (h *OrderHandler) FailOrder(
	ctx context.Context,
	req *orderv1.UpdateOrderRequest,
) (*orderv1.UpdateOrderResponse, error) {

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order_id is required",
		)
	}

	err := h.updateOrderUseCase.Fail(
		ctx,
		req.GetOrderId(),
	)

	if err != nil {
		return nil, MapError(err)
	}

	return &orderv1.UpdateOrderResponse{
		OrderId: req.GetOrderId(),
		Status:  "FAILED",
	}, nil
}
