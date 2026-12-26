package order

import (
	"testing"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
)

func validItem(t *testing.T) OrderItem {
	t.Helper()
	quantity, err := valueobject.NewQuantity(2)
	if err != nil {
		t.Fatal(err)
	}
	return NewOrderItem(valueobject.NewProductID(), quantity)
}

func TestRestoreOrderItem(t *testing.T) {
	item := validItem(t)
	tests := []struct {
		name     string
		id       valueobject.OrderItemID
		product  valueobject.ProductID
		quantity valueobject.Quantity
		wantErr  bool
	}{
		{name: "valid", id: item.ID(), product: item.ProductID(), quantity: item.Quantity()},
		{name: "zero item ID", product: item.ProductID(), quantity: item.Quantity(), wantErr: true},
		{name: "zero product ID", id: item.ID(), quantity: item.Quantity(), wantErr: true},
		{name: "zero quantity", id: item.ID(), product: item.ProductID(), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RestoreOrderItem(tt.id, tt.product, tt.quantity)
			if (err != nil) != tt.wantErr {
				t.Fatalf("RestoreOrderItem error = %v, wantErr %t", err, tt.wantErr)
			}
			if err == nil && (got.ID() != tt.id || got.ProductID() != tt.product || got.Quantity() != tt.quantity) {
				t.Errorf("restored item = %+v, want supplied values", got)
			}
		})
	}
}
