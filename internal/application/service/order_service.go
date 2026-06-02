package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/mjmichael73/go-acl-pattern/internal/domain/order"
	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
	"github.com/mjmichael73/go-acl-pattern/pkg/logger"
	"go.uber.org/zap"
)

// CreateOrderRequest is the input DTO for creating an order
type CreateOrderRequest struct {
	CustomerID      string
	ShippingAddress CreateOrderAddressRequest
	Items           []CreateOrderItemRequest
	Priority        string
	Currency        string
}

// CreateOrderAddressRequest holds address data for order creation
type CreateOrderAddressRequest struct {
	Line1, Line2, City, State, PostalCode, CountryCode string
}

// CreateOrderItemRequest holds item data for order creation
type CreateOrderItemRequest struct {
	SKU       string
	Name      string
	Quantity  int
	UnitPrice float64 // In dollars
	WeightKg  float64
	Barcode   string
}

// OrderResponse is the output DTO returned by the application service
type OrderResponse struct {
	ID              string
	LegacyOrderNo   string
	Status          string
	Priority        string
	EstimatedDays   int
	Customer        CustomerResponse
	ShippingAddress AddressResponse
	Items           []OrderItemResponse
	Subtotal        float64
	Tax             float64
	ShippingCost    float64
	Total           float64
	Currency        string
	IsInternational bool
	PlacedAt        string
	UpdatedAt       string
}

// CustomerResponse holds customer data in responses
type CustomerResponse struct {
	ID    string
	Name  string
	Email string
}

// AddressResponse holds address data in responses
type AddressResponse struct {
	Line1, Line2, City, State, PostalCode, CountryCode string
}

// OrderItemResponse holds order item data in responses
type OrderItemResponse struct {
	SKU        string
	Name       string
	Quantity   int
	UnitPrice  float64
	TotalPrice float64
	WeightKg   float64
	Barcode    string
}

// OrderService contains the application use cases for order management
type OrderService struct {
	orderRepository order.Repository
}

// NewOrderService creates a new OrderService
func NewOrderService(orderRepo order.Repository) *OrderService {
	return &OrderService{
		orderRepository: orderRepo,
	}
}

// GetOrder retrieves a single order by its legacy order number
func (s *OrderService) GetOrder(ctx context.Context, legacyOrderNo string) (*OrderResponse, error) {
	logger.Info("Application service: getting order", zap.String("legacy_order_no", legacyOrderNo))

	domainOrder, err := s.orderRepository.FindByLegacyOrderNo(ctx, legacyOrderNo)
	if err != nil {
		return nil, err
	}

	return s.toOrderResponse(domainOrder), nil
}

// GetOrdersByCustomer retrieves all orders for a customer
func (s *OrderService) GetOrdersByCustomer(ctx context.Context, customerID string) ([]*OrderResponse, error) {
	logger.Info("Application service: getting orders for customer",
		zap.String("customer_id", customerID))

	orders, err := s.orderRepository.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	responses := make([]*OrderResponse, 0, len(orders))
	for _, o := range orders {
		responses = append(responses, s.toOrderResponse(o))
	}

	return responses, nil
}

// CreateOrder creates a new order
func (s *OrderService) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*OrderResponse, error) {
	logger.Info("Application service: creating order",
		zap.String("customer_id", req.CustomerID),
		zap.Int("item_count", len(req.Items)),
	)

	// Validate and parse priority
	priority, err := order.ParsePriority(req.Priority)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrInvalidInput, "invalid priority value", err)
	}

	// Set default currency
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	// Build shipping address
	shippingAddress, err := order.NewAddress(
		req.ShippingAddress.Line1,
		req.ShippingAddress.Line2,
		req.ShippingAddress.City,
		req.ShippingAddress.State,
		req.ShippingAddress.PostalCode,
		req.ShippingAddress.CountryCode,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrInvalidInput, "invalid shipping address", err)
	}

	// Build order items
	orderItems, err := s.buildOrderItems(req.Items, currency)
	if err != nil {
		return nil, err
	}

	// Create the domain order
	newOrder, err := order.NewOrder(
		uuid.NewString(),
		order.Customer{ID: req.CustomerID},
		orderItems,
		shippingAddress,
		priority,
		currency,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrInvalidInput, "failed to create order", err)
	}

	// Persist via the repository (which goes through the ACL → legacy ERP)
	if err := s.orderRepository.Save(ctx, newOrder); err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to save order", err)
	}

	logger.Info("Application service: order created successfully",
		zap.String("domain_id", newOrder.ID),
		zap.String("legacy_order_no", newOrder.LegacyOrderNo),
	)

	return s.toOrderResponse(newOrder), nil
}

// buildOrderItems converts request DTOs to domain OrderItems
func (s *OrderService) buildOrderItems(items []CreateOrderItemRequest, currency string) ([]order.OrderItem, error) {
	if len(items) == 0 {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "at least one item is required")
	}

	orderItems := make([]order.OrderItem, 0, len(items))
	for _, item := range items {
		if item.SKU == "" {
			return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "item SKU is required")
		}
		if item.Quantity <= 0 {
			return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "item quantity must be greater than zero")
		}

		// Convert dollar amounts to cents for Money value object
		unitPriceCents := int64(item.UnitPrice * 100)
		totalPriceCents := unitPriceCents * int64(item.Quantity)

		unitPrice, err := order.NewMoney(unitPriceCents, currency)
		if err != nil {
			return nil, pkgerrors.Wrap(pkgerrors.ErrInvalidInput, "invalid unit price", err)
		}
		totalPrice, err := order.NewMoney(totalPriceCents, currency)
		if err != nil {
			return nil, pkgerrors.Wrap(pkgerrors.ErrInvalidInput, "invalid total price", err)
		}

		orderItems = append(orderItems, order.OrderItem{
			SKU:        item.SKU,
			Name:       item.Name,
			Quantity:   item.Quantity,
			UnitPrice:  unitPrice,
			TotalPrice: totalPrice,
			WeightKg:   item.WeightKg,
			Barcode:    item.Barcode,
		})
	}

	return orderItems, nil
}

// toOrderResponse maps a domain Order to an OrderResponse DTO.
// This prevents domain objects from leaking into the API layer.
func (s *OrderService) toOrderResponse(o *order.Order) *OrderResponse {
	items := make([]OrderItemResponse, 0, len(o.Items))
	for _, item := range o.Items {
		items = append(items, OrderItemResponse{
			SKU:        item.SKU,
			Name:       item.Name,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice.ToFloat(),
			TotalPrice: item.TotalPrice.ToFloat(),
			WeightKg:   item.WeightKg,
			Barcode:    item.Barcode,
		})
	}

	return &OrderResponse{
		ID:            o.ID,
		LegacyOrderNo: o.LegacyOrderNo,
		Status:        o.Status.String(),
		Priority:      o.Priority.String(),
		EstimatedDays: o.Priority.EstimatedDeliveryDays(),
		Customer: CustomerResponse{
			ID:    o.Customer.ID,
			Name:  o.Customer.Name,
			Email: o.Customer.Email,
		},
		ShippingAddress: AddressResponse{
			Line1:       o.ShippingAddress.Line1,
			Line2:       o.ShippingAddress.Line2,
			City:        o.ShippingAddress.City,
			State:       o.ShippingAddress.State,
			PostalCode:  o.ShippingAddress.PostalCode,
			CountryCode: o.ShippingAddress.CountryCode,
		},
		Items:           items,
		Subtotal:        o.Subtotal.ToFloat(),
		Tax:             o.Tax.ToFloat(),
		ShippingCost:    o.ShippingCost.ToFloat(),
		Total:           o.Total.ToFloat(),
		Currency:        o.Total.Currency,
		IsInternational: o.IsInternational,
		PlacedAt:        o.PlacedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:       o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
