package handler

import (
	"context"
	"errors"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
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
}

func NewOrderHandler(
	reserveStockUseCase *usecase.ReserveStockUseCase,
	createPaymentUseCase *usecase.CreatePaymentUseCase,
	cancelPaymentUseCase *usecase.CancelPaymentUseCase,
	createDeliveryUseCase *usecase.CreateDeliveryUseCase,
	getDeliveryUseCase *usecase.GetDeliveryUseCase,
	createOrderUseCase *usecase.CreateOrderUseCase,
	getOrderUseCase *usecase.GetOrderUseCase,
) *OrderHandler {
	return &OrderHandler{
		reserveStockUseCase:   reserveStockUseCase,
		createPaymentUseCase:  createPaymentUseCase,
		cancelPaymentUseCase:  cancelPaymentUseCase,
		createDeliveryUseCase: createDeliveryUseCase,
		getDeliveryUseCase:    getDeliveryUseCase,
		createOrderUseCase:    createOrderUseCase,
		getOrderUseCase:       getOrderUseCase,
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
		return nil, status.Errorf(
			codes.Internal,
			"create order: %v",
			err,
		)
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
		if errors.Is(err, repository.ErrorOrderNotFound) {
			return nil, status.Error(
				codes.NotFound,
				"order not found",
			)
		}

		return nil, status.Error(
			codes.Internal,
			"failed to get order",
		)
	}

	return &orderv1.GetOrderResponse{
		OrderId:    order.ID().String(),
		CustomerId: order.CustomerID().String(),
		Status:     string(order.Status()),
	}, nil
}
