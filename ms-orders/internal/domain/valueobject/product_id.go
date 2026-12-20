package valueobject

import (
	"fmt"

	"github.com/google/uuid"
)

type ProductID struct {
	value uuid.UUID
}

func NewProductID() ProductID {
	return ProductID{
		value: uuid.New(),
	}
}

func ParseProductID(value string) (ProductID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return ProductID{}, fmt.Errorf("parse product id: %w", err)
	}

	return ProductID{
		value: id,
	}, nil
}

func (id ProductID) String() string {
	return id.value.String()
}

func (id ProductID) IsZero() bool {
	return id.value == uuid.Nil
}
