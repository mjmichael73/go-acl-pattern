package adapter

import (
	"context"

	"github.com/mjmichael73/go-acl-pattern/internal/acl/facade"
	"github.com/mjmichael73/go-acl-pattern/internal/acl/translator"
	"github.com/mjmichael73/go-acl-pattern/internal/domain/order"
	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
	"github.com/mjmichael73/go-acl-pattern/pkg/logger"
	"go.uber.org/zap"
)

// ERPOrderAdapter implements the order.Repository interface by translating
// all interactions through the Anti-Corruption Layer.
//
// This is where everything comes together:
//   - The Facade provides a clean gateway to the legacy system
//   - The Translator converts between legacy and domain models
//   - The Adapter implements the domain-defined Repository contract
//
// The application layer only sees the order.Repository interface —
// it never knows anything about the legacy ERP system.
type ERPOrderAdapter struct {
	facade     *facade.LegacyERPFacade
	translator *translator.OrderTranslator
}

// NewERPOrderAdapter creates a new ERPOrderAdapter
func NewERPOrderAdapter(
	erpFacade *facade.LegacyERPFacade,
	orderTranslator *translator.OrderTranslator,
) *ERPOrderAdapter {
	return &ERPOrderAdapter{
		facade:     erpFacade,
		translator: orderTranslator,
	}
}

// FindByID retrieves an order by domain ID.
// In this implementation, the domain ID maps to the legacy order number.
func (a *ERPOrderAdapter) FindByID(ctx context.Context, id string) (*order.Order, error) {
	return a.FindByLegacyOrderNo(ctx, id)
}

// FindByLegacyOrderNo retrieves an order by the legacy system's order number.
// This is the primary lookup mechanism when we know the legacy order number.
func (a *ERPOrderAdapter) FindByLegacyOrderNo(ctx context.Context, legacyOrderNo string) (*order.Order, error) {
	logger.Info("Adapter: finding order by legacy order number",
		zap.String("legacy_order_no", legacyOrderNo),
	)

	// Step 1: Use the Facade to fetch from the legacy ERP
	erpData, err := a.facade.FetchOrder(ctx, legacyOrderNo)
	if err != nil {
		return nil, err // Error is already well-structured from the Facade
	}

	// Step 2: Use the Translator to convert to our domain model
	domainOrder, err := a.translator.ToDomain(erpData)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation,
			"failed to translate ERP order to domain model", err)
	}

	logger.Info("Adapter: successfully retrieved and translated order",
		zap.String("legacy_order_no", legacyOrderNo),
		zap.String("domain_id", domainOrder.ID),
		zap.String("status", domainOrder.Status.String()),
	)

	return domainOrder, nil
}

// FindByCustomerID retrieves all orders for a customer.
// The customerID here is the legacy customer number.
func (a *ERPOrderAdapter) FindByCustomerID(ctx context.Context, customerID string) ([]*order.Order, error) {
	logger.Info("Adapter: finding orders by customer ID",
		zap.String("customer_id", customerID),
	)

	// Step 1: Fetch from the legacy ERP via the Facade
	erpOrders, err := a.facade.FetchOrdersByCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}

	if len(erpOrders) == 0 {
		return []*order.Order{}, nil
	}

	// Step 2: Translate all orders (bad records are logged and skipped)
	domainOrders, err := a.translator.ToDomainList(erpOrders)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation,
			"failed to translate ERP orders to domain models", err)
	}

	logger.Info("Adapter: successfully retrieved and translated orders",
		zap.String("customer_id", customerID),
		zap.Int("order_count", len(domainOrders)),
	)

	return domainOrders, nil
}

// Save creates or updates an order in the legacy ERP system.
// For this implementation, we only support creating new orders
// (the legacy system doesn't support updates through the API).
func (a *ERPOrderAdapter) Save(ctx context.Context, o *order.Order) error {
	if o == nil {
		return pkgerrors.New(pkgerrors.ErrInvalidInput, "order cannot be nil")
	}

	// Only handle new orders (legacy system doesn't support updates via API)
	if o.LegacyOrderNo != "" {
		logger.Warn("Adapter: update not supported for existing legacy orders",
			zap.String("legacy_order_no", o.LegacyOrderNo),
		)
		return pkgerrors.New(pkgerrors.ErrExternalSystem,
			"the legacy ERP system does not support order updates via API")
	}

	logger.Info("Adapter: saving new order to legacy ERP",
		zap.String("customer_id", o.Customer.ID),
		zap.Int("item_count", len(o.Items)),
	)

	// Step 1: Translate domain order to ERP create data
	erpCreateData, err := a.translator.ToERPCreateData(
		o.Customer.ID,
		o.Items,
		o.ShippingAddress,
		o.Priority,
		o.Total.Currency,
	)
	if err != nil {
		return pkgerrors.Wrap(pkgerrors.ErrTranslation,
			"failed to translate domain order to ERP create data", err)
	}

	// Step 2: Submit to the legacy ERP via the Facade
	erpResult, err := a.facade.SubmitOrder(ctx, erpCreateData)
	if err != nil {
		return pkgerrors.Wrap(pkgerrors.ErrExternalSystem,
			"failed to submit order to legacy ERP", err)
	}

	// Step 3: Update the domain order with the legacy-assigned order number
	o.LegacyOrderNo = erpResult.LegacyOrderNo

	logger.Info("Adapter: order successfully saved to legacy ERP",
		zap.String("legacy_order_no", o.LegacyOrderNo),
	)

	return nil
}
