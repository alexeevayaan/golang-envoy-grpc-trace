package domain

import (
	"time"

	"github.com/google/uuid"
)

type Shipment struct {
	ID         uuid.UUID `json:"id"`
	Route      string    `json:"route"`
	Price      int       `json:"price"`
	Status     string    `json:"status"`
	CustomerID uuid.UUID `json:"customer_id"`
	CreatedAt  time.Time `json:"created_at"`
}
