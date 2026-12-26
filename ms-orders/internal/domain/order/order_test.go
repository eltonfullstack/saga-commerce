package order

import (
	"errors"
	"testing"
	"time"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
)

func TestNewOrder(t *testing.T) {
	customer := valueobject.NewCustomerID()
	item := validItem(t)
	invalidID := OrderItem{productID: item.ProductID(), quantity: item.Quantity()}
	invalidProduct := OrderItem{id: item.ID(), quantity: item.Quantity()}
	invalidQuantity := OrderItem{id: item.ID(), productID: item.ProductID()}
	tests := []struct {
		name     string
		customer valueobject.CustomerID
		items    []OrderItem
		wantErr  bool
	}{
		{name: "valid", customer: customer, items: []OrderItem{item}},
		{name: "zero customer", items: []OrderItem{item}, wantErr: true},
		{name: "no items", customer: customer, wantErr: true},
		{name: "zero item ID", customer: customer, items: []OrderItem{invalidID}, wantErr: true},
		{name: "zero product ID", customer: customer, items: []OrderItem{invalidProduct}, wantErr: true},
		{name: "zero quantity", customer: customer, items: []OrderItem{invalidQuantity}, wantErr: true},
		{name: "duplicate product", customer: customer, items: []OrderItem{item, NewOrderItem(item.ProductID(), item.Quantity())}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewOrder(tt.customer, tt.items)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewOrder error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil && (got.ID().IsZero() || got.CustomerID() != tt.customer || got.Status() != OrderStatusPending || len(got.Items()) != 1 || got.Items()[0] != item || got.CreatedAt().IsZero() || !got.UpdatedAt().Equal(got.CreatedAt())) {
				t.Errorf("unexpected created order: %+v", got)
			}
		})
	}
}

func TestOrderItemsAreCopied(t *testing.T) {
	item := validItem(t)
	items := []OrderItem{item}
	order, err := NewOrder(valueobject.NewCustomerID(), items)
	if err != nil {
		t.Fatal(err)
	}
	items[0] = validItem(t)
	returned := order.Items()
	returned[0] = validItem(t)
	if got := order.Items()[0]; got != item {
		t.Errorf("order item changed after modifying slices: got %+v, want %+v", got, item)
	}
}

func TestRestoreOrder(t *testing.T) {
	id := valueobject.NewOrderID()
	customer := valueobject.NewCustomerID()
	item := validItem(t)
	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	tests := []struct {
		name     string
		id       valueobject.OrderID
		customer valueobject.CustomerID
		status   OrderStatus
		items    []OrderItem
		wantErr  bool
	}{
		{name: "pending", id: id, customer: customer, status: OrderStatusPending, items: []OrderItem{item}},
		{name: "confirmed", id: id, customer: customer, status: OrderStatusConfirmed, items: []OrderItem{item}},
		{name: "canceled", id: id, customer: customer, status: OrderStatusCanceled, items: []OrderItem{item}},
		{name: "failed", id: id, customer: customer, status: OrderStatusFailed, items: []OrderItem{item}},
		{name: "zero ID", customer: customer, status: OrderStatusPending, items: []OrderItem{item}, wantErr: true},
		{name: "zero customer", id: id, status: OrderStatusPending, items: []OrderItem{item}, wantErr: true},
		{name: "invalid status", id: id, customer: customer, status: "UNKNOWN", items: []OrderItem{item}, wantErr: true},
		{name: "no items", id: id, customer: customer, status: OrderStatusPending, wantErr: true},
		{name: "zero item ID", id: id, customer: customer, status: OrderStatusPending, items: []OrderItem{{productID: item.ProductID(), quantity: item.Quantity()}}, wantErr: true},
		{name: "zero product ID", id: id, customer: customer, status: OrderStatusPending, items: []OrderItem{{id: item.ID(), quantity: item.Quantity()}}, wantErr: true},
		{name: "zero quantity", id: id, customer: customer, status: OrderStatusPending, items: []OrderItem{{id: item.ID(), productID: item.ProductID()}}, wantErr: true},
		{name: "duplicate product", id: id, customer: customer, status: OrderStatusPending, items: []OrderItem{item, NewOrderItem(item.ProductID(), item.Quantity())}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RestoreOrder(tt.id, tt.customer, tt.status, tt.items, created, updated)
			if (err != nil) != tt.wantErr {
				t.Fatalf("RestoreOrder error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil && (got.ID() != tt.id || got.CustomerID() != tt.customer || got.Status() != tt.status || len(got.Items()) != 1 || got.Items()[0] != item || !got.CreatedAt().Equal(created) || !got.UpdatedAt().Equal(updated)) {
				t.Errorf("unexpected restored order: %+v", got)
			}
			if err == nil {
				tt.items[0] = validItem(t)
				if got.Items()[0] != item {
					t.Error("restored order shares input items")
				}
			}
		})
	}
}

func TestOrderStatusTransitions(t *testing.T) {
	operations := []struct {
		name string
		want OrderStatus
		run  func(*Order) error
	}{
		{name: "confirm", want: OrderStatusConfirmed, run: (*Order).Confirm},
		{name: "cancel", want: OrderStatusCanceled, run: (*Order).Cancel},
		{name: "fail", want: OrderStatusFailed, run: (*Order).Fail},
	}
	statuses := []OrderStatus{OrderStatusPending, OrderStatusConfirmed, OrderStatusCanceled, OrderStatusFailed}
	for _, op := range operations {
		for _, initial := range statuses {
			t.Run(op.name+"/"+string(initial), func(t *testing.T) {
				oldTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
				order, err := RestoreOrder(valueobject.NewOrderID(), valueobject.NewCustomerID(), initial, []OrderItem{validItem(t)}, oldTime, oldTime)
				if err != nil {
					t.Fatal(err)
				}
				err = op.run(&order)
				if initial == OrderStatusPending {
					if err != nil || order.Status() != op.want || !order.UpdatedAt().After(oldTime) || !order.CreatedAt().Equal(oldTime) {
						t.Errorf("transition: status=%s, updated=%s, err=%v", order.Status(), order.UpdatedAt(), err)
					}
				} else if !errors.Is(err, ErrInvalidOrderTransition) || order.Status() != initial || !order.UpdatedAt().Equal(oldTime) {
					t.Errorf("invalid transition: status=%s, updated=%s, err=%v", order.Status(), order.UpdatedAt(), err)
				}
			})
		}
	}
}

func TestParseOrderStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    OrderStatus
		wantErr bool
	}{
		{name: "pending", input: "PENDING", want: OrderStatusPending},
		{name: "confirmed", input: "CONFIRMED", want: OrderStatusConfirmed},
		{name: "canceled", input: "CANCELED", want: OrderStatusCanceled},
		{name: "failed", input: "FAILED", want: OrderStatusFailed},
		{name: "invalid", input: "UNKNOWN", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseOrderStatus(tt.input)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("ParseOrderStatus(%q) = %q, %v; want %q, wantErr %t", tt.input, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
