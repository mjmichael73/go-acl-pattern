package order

import (
	"time"

	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
)

// OrderItem represents a line item in an order
type OrderItem struct {
	SKU        string
	Name       string
	Quantity   int
	UnitPrice  Money
	TotalPrice Money
	WeightKg   float64
	Barcode    string
}

// Order is the central aggregate in our domain
// It represents an order in our system's ubiquitous language
type Order struct {
	ID              string
	LegacyOrderNo   string // Reference to the legacy system's order number
	Status          Status
	Priority        Priority
	Customer        Customer
	ShippingAddress Address
	Items           []OrderItem
	Subtotal        Money
	Tax             Money
	ShippingCost    Money
	Total           Money
	IsInternational bool
	PlacedAt        time.Time
	UpdatedAt       time.Time
}

// Customer is an embedded value object within an order
// (a simplified projection of the customer aggregate)
type Customer struct {
	ID    string
	Name  string
	Email string
}

// NewOrder creates a new Order with validation
func NewOrder(
	id string,
	customer Customer,
	items []OrderItem,
	shippingAddress Address,
	priority Priority,
	currency string,
) (*Order, error) {
	if id == "" {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "order ID is required")
	}
	if customer.ID == "" {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "customer is required")
	}
	if len(items) == 0 {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "order must have at least one item")
	}

	// Calculate subtotal from items
	subtotal, err := NewMoney(0, currency)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		subtotal, err = subtotal.Add(item.TotalPrice)
		if err != nil {
			return nil, err
		}
	}

	return &Order{
		ID:              id,
		Status:          StatusPending,
		Priority:        priority,
		Customer:        customer,
		ShippingAddress: shippingAddress,
		Items:           items,
		Subtotal:        subtotal,
		IsInternational: shippingAddress.IsInternational(),
		PlacedAt:        time.Now(),
		UpdatedAt:       time.Now(),
	}, nil
}

// UpdateStatus transitions the order to a new status
func (o *Order) UpdateStatus(newStatus Status) error {
	if !o.Status.CanTransitionTo(newStatus) {
		return pkgerrors.New(pkgerrors.ErrInvalidInput,
			"invalid status transition from "+o.Status.String()+" to "+newStatus.String())
	}
	o.Status = newStatus
	o.UpdatedAt = time.Now()
	return nil
}

// ItemCount returns the total number of items in the order
func (o *Order) ItemCount() int {
	total := 0
	for _, item := range o.Items {
		total += item.Quantity
	}
	return total
}

// TotalWeight returns the total weight of all items in kilograms
func (o *Order) TotalWeight() float64 {
	var total float64
	for _, item := range o.Items {
		total += item.WeightKg * float64(item.Quantity)
	}
	return total
}

// IsDelivered checks if the order has been delivered
func (o *Order) IsDelivered() bool {
	return o.Status == StatusDelivered
}

// IsCancellable checks if the order can be cancelled
func (o *Order) IsCancellable() bool {
	return o.Status == StatusPending || o.Status == StatusProcessing
}
