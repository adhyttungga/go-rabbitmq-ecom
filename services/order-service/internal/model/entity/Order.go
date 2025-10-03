package entity

import "github.com/google/uuid"

type Item struct {
	ProductId uuid.UUID `json:"product_id" validate:"required"`
	Quantity  int64     `json:"quantity" validate:"required"`
}

type Order struct {
	Id              uuid.UUID `json:"id" validate:"omitempty"`
	CustomerId      uuid.UUID `json:"customer_id" validate:"required"`
	TotalAmount     int64     `json:"total_amount" validate:"required"`
	Status          string    `json:"status:" validate:"required, oneof=pending processing shipped delivered cancelled"` // The current state of the order
	LineItems       []Item    `json:"line_items"`                                                                        // A collection of products and quantities inclued in the order
	ShippingAddress string    `json:"shipping_address" validate:"required"`                                              // Details aboute the payment method used
	CreatedAt       int64     `json:"created_at" validate:"required"`                                                    // The timestamp when the order was placed
}
