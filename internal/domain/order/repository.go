package order

import "context"

// Repository defines the contract for order persistence.
// This interface lives in the domain and is implemented in the infrastructure layer.
type Repository interface {
	// FindByID retrieves an order by its domain ID
	FindByID(ctx context.Context, id string) (*Order, error)

	// FindByLegacyOrderNo retrieves an order by the legacy system's order number
	FindByLegacyOrderNo(ctx context.Context, legacyOrderNo string) (*Order, error)

	// FindByCustomerID retrieves all orders for a customer
	FindByCustomerID(ctx context.Context, customerID string) ([]*Order, error)

	// Save persists an order (create or update)
	Save(ctx context.Context, order *Order) error
}
