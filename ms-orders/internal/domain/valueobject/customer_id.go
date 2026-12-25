package valueobject

import (
	"fmt"

	"github.com/google/uuid"
)

type CustomerID struct {
	value uuid.UUID
}

func NewCustomerID() CustomerID {
	return CustomerID{
		value: uuid.New(),
	}
}

func ParseCustomerID(value string) (CustomerID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return CustomerID{}, fmt.Errorf("parse customer id: %w", err)
	}

	return CustomerID{
		value: id,
	}, nil
}

func (id CustomerID) String() string {
	return id.value.String()
}

func (id CustomerID) IsZero() bool {
	return id.value == uuid.Nil
}
