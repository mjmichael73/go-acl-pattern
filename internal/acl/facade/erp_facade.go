package facade

import (
	"context"

	"github.com/mjmichael73/go-acl-pattern/internal/infrastructure/legacy"
	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
	"github.com/mjmichael73/go-acl-pattern/pkg/logger"
	"go.uber.org/zap"
)

// ERPOrderData is the facade's simplified view of an order from the legacy ERP.
// This is NOT the domain model — it's an intermediate representation that is
// cleaner than the legacy model but hasn't yet been translated to domain concepts.
type ERPOrderData struct {
	LegacyOrderNo string
	LegacyOrder   *legacy.LegacyOrder
}

// ERPCustomerData is the facade's simplified view of a customer from the legacy ERP
type ERPCustomerData struct {
	LegacyCustomerNo string
	LegacyCustomer   *legacy.LegacyCustomer
}

// ERPCreateOrderData holds the data needed to create an order in the legacy ERP
type ERPCreateOrderData struct {
	CustomerNo      string
	PriorityCode    int
	ShippingAddress ERPAddressData
	Currency        string
	LineItems       []ERPLineItemData
}

// ERPAddressData holds address information for ERP operations
type ERPAddressData struct {
	Line1, Line2, City, State, PostalCode, CountryCode string
}

// ERPLineItemData holds line item data for ERP operations
type ERPLineItemData struct {
	PartNumber  string
	Description string
	Quantity    int
	UnitPrice   float64 // In cents
	TotalPrice  float64 // In cents
	WeightLbs   float64
	Barcode     string
}

// LegacyERPFacade provides a simplified, stable interface to the legacy ERP system.
// It hides the complexity of the raw legacy client and provides meaningful error messages.
type LegacyERPFacade struct {
	client *legacy.Client
}

// NewLegacyERPFacade creates a new LegacyERPFacade
func NewLegacyERPFacade(client *legacy.Client) *LegacyERPFacade {
	return &LegacyERPFacade{client: client}
}

// FetchOrder retrieves an order from the legacy ERP system.
// The Facade handles connection errors, retries, and provides clean error semantics.
func (f *LegacyERPFacade) FetchOrder(ctx context.Context, legacyOrderNo string) (*ERPOrderData, error) {
	if legacyOrderNo == "" {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "legacy order number is required")
	}

	logger.Info("Facade: fetching order from legacy ERP", zap.String("legacy_order_no", legacyOrderNo))

	legacyOrder, err := f.client.GetOrder(ctx, legacyOrderNo)
	if err != nil {
		return nil, err // Already wrapped by the client
	}

	return &ERPOrderData{
		LegacyOrderNo: legacyOrderNo,
		LegacyOrder:   legacyOrder,
	}, nil
}

// FetchOrdersByCustomer retrieves all orders for a customer from the legacy ERP
func (f *LegacyERPFacade) FetchOrdersByCustomer(ctx context.Context, legacyCustomerNo string) ([]*ERPOrderData, error) {
	if legacyCustomerNo == "" {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "legacy customer number is required")
	}

	logger.Info("Facade: fetching orders for customer", zap.String("customer_no", legacyCustomerNo))

	legacyOrders, err := f.client.ListOrdersByCustomer(ctx, legacyCustomerNo)
	if err != nil {
		return nil, err
	}

	result := make([]*ERPOrderData, 0, len(legacyOrders))
	for i := range legacyOrders {
		result = append(result, &ERPOrderData{
			LegacyOrderNo: legacyOrders[i].OrdNo,
			LegacyOrder:   &legacyOrders[i],
		})
	}

	return result, nil
}

// SubmitOrder creates a new order in the legacy ERP system
func (f *LegacyERPFacade) SubmitOrder(ctx context.Context, data *ERPCreateOrderData) (*ERPOrderData, error) {
	if data == nil {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "create order data is required")
	}

	logger.Info("Facade: submitting order to legacy ERP",
		zap.String("customer_no", data.CustomerNo),
		zap.Int("item_count", len(data.LineItems)),
	)

	// Map facade data to the legacy request format
	legacyLineItems := make([]legacy.LegacyLineItem, 0, len(data.LineItems))
	for i, item := range data.LineItems {
		legacyLineItems = append(legacyLineItems, legacy.LegacyLineItem{
			LineNo:  i + 1,
			PrtNo:   item.PartNumber,
			PrtDesc: item.Description,
			Qty:     item.Quantity,
			UntPrc:  item.UnitPrice,
			LinAmt:  item.TotalPrice,
			WgtLbs:  item.WeightLbs,
			UPC:     item.Barcode,
		})
	}

	legacyReq := &legacy.LegacyOrderRequest{
		CustNo:    data.CustomerNo,
		PriFlg:    data.PriorityCode,
		ShpAddr1:  data.ShippingAddress.Line1,
		ShpAddr2:  data.ShippingAddress.Line2,
		ShpCity:   data.ShippingAddress.City,
		ShpSt:     data.ShippingAddress.State,
		ShpZip:    data.ShippingAddress.PostalCode,
		ShpCntry:  data.ShippingAddress.CountryCode,
		CurCd:     data.Currency,
		LineItems: legacyLineItems,
	}

	createdOrder, err := f.client.CreateOrder(ctx, legacyReq)
	if err != nil {
		return nil, err
	}

	return &ERPOrderData{
		LegacyOrderNo: createdOrder.OrdNo,
		LegacyOrder:   createdOrder,
	}, nil
}

// FetchCustomer retrieves a customer from the legacy ERP
func (f *LegacyERPFacade) FetchCustomer(ctx context.Context, legacyCustomerNo string) (*ERPCustomerData, error) {
	if legacyCustomerNo == "" {
		return nil, pkgerrors.New(pkgerrors.ErrInvalidInput, "customer number is required")
	}

	logger.Info("Facade: fetching customer from legacy ERP", zap.String("customer_no", legacyCustomerNo))

	legacyCustomer, err := f.client.GetCustomer(ctx, legacyCustomerNo)
	if err != nil {
		return nil, err
	}

	return &ERPCustomerData{
		LegacyCustomerNo: legacyCustomerNo,
		LegacyCustomer:   legacyCustomer,
	}, nil
}
