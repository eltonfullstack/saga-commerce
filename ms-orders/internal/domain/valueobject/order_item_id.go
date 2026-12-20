package valueobject

import (
	"fmt"

	"github.com/google/uuid"
)

type OrderItemID struct {
	value uuid.UUID
}

func NewOrderItemID() OrderItemID {
	return OrderItemID{
		value: uuid.New(),
	}
}

func ParseOrderItemID(value string) (OrderItemID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return OrderItemID{}, fmt.Errorf("parse order item id: %w", err)
	}

	return OrderItemID{
		value: id,
	}, nil
}

func (id OrderItemID) String() string {
	return id.value.String()
}

func (id OrderItemID) IsZero() bool {
	return id.value == uuid.Nil
}
