package translator

import (
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/mjmichael73/go-acl-pattern/internal/acl/facade"
	"github.com/mjmichael73/go-acl-pattern/internal/domain/order"
	"github.com/mjmichael73/go-acl-pattern/internal/infrastructure/legacy"
	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
	"github.com/mjmichael73/go-acl-pattern/pkg/logger"
	"go.uber.org/zap"
)

// OrderTranslator is responsible for translating between legacy ERP data
// and our clean domain model. This is the core of the Anti-Corruption Layer.
type OrderTranslator struct{}

// NewOrderTranslator creates a new OrderTranslator
func NewOrderTranslator() *OrderTranslator {
	return &OrderTranslator{}
}

// ToDomain translates a legacy ERP order into our clean domain Order model.
// This is the most critical method in the ACL — it ensures that NONE of
// the legacy system's concepts leak into our domain.
func (t *OrderTranslator) ToDomain(erpData *facade.ERPOrderData) (*order.Order, error) {
	if erpData == nil || erpData.LegacyOrder == nil {
		return nil, pkgerrors.New(pkgerrors.ErrTranslation, "ERP order data is nil")
	}

	legacyOrder := erpData.LegacyOrder

	logger.Debug("Translating legacy order to domain",
		zap.String("legacy_order_no", legacyOrder.OrdNo),
		zap.Int("legacy_status", legacyOrder.OrdSts),
	)

	// Translate status code → domain Status
	domainStatus, err := t.translateStatus(legacyOrder.OrdSts)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate order status", err)
	}

	// Translate priority code → domain Priority
	domainPriority, err := t.translatePriority(legacyOrder.PriFlg)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate order priority", err)
	}

	// Translate shipping address
	shippingAddress, err := order.NewAddress(
		legacyOrder.ShpAddr1,
		legacyOrder.ShpAddr2,
		legacyOrder.ShpCity,
		legacyOrder.ShpSt,
		legacyOrder.ShpZip,
		legacyOrder.ShpCntry,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate shipping address", err)
	}

	// Translate currency
	currency := legacyOrder.CurCd
	if currency == "" {
		currency = "USD"
	}

	// Translate line items ("part numbers" → "products")
	items, err := t.translateLineItems(legacyOrder.LineItems, currency)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate line items", err)
	}

	// Translate financial amounts: legacy stores as cents in float64
	subtotal, err := order.NewMoney(int64(legacyOrder.TotAmt-legacyOrder.TaxAmt-legacyOrder.ShpAmt), currency)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate subtotal", err)
	}
	tax, err := order.NewMoney(int64(legacyOrder.TaxAmt), currency)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate tax", err)
	}
	shippingCost, err := order.NewMoney(int64(legacyOrder.ShpAmt), currency)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate shipping cost", err)
	}
	total, err := order.NewMoney(int64(legacyOrder.TotAmt), currency)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate total", err)
	}

	// Translate timestamps (legacy uses Unix epoch as string)
	placedAt, err := t.translateTimestamp(legacyOrder.CrtTs)
	if err != nil {
		logger.Warn("Failed to parse created timestamp, using zero value",
			zap.String("raw_timestamp", legacyOrder.CrtTs))
		placedAt = time.Time{}
	}

	updatedAt, err := t.translateTimestamp(legacyOrder.UpdTs)
	if err != nil {
		updatedAt = placedAt
	}

	// Translate order date (legacy format: YYYYMMDD)
	// (already captured in placedAt from CrtTs above)

	// Build the clean domain order
	domainOrder := &order.Order{
		ID:            uuid.NewString(), // Generate a new domain ID
		LegacyOrderNo: legacyOrder.OrdNo,
		Status:        domainStatus,
		Priority:      domainPriority,
		Customer: order.Customer{
			ID:    legacyOrder.CustNo,
			Name:  legacyOrder.CustNm,
			Email: legacyOrder.CustEml,
		},
		ShippingAddress: shippingAddress,
		Items:           items,
		Subtotal:        subtotal,
		Tax:             tax,
		ShippingCost:    shippingCost,
		Total:           total,
		IsInternational: legacyOrder.IntnlFlg == 1,
		PlacedAt:        placedAt,
		UpdatedAt:       updatedAt,
	}

	logger.Debug("Successfully translated legacy order to domain",
		zap.String("domain_id", domainOrder.ID),
		zap.String("status", domainOrder.Status.String()),
		zap.String("priority", domainOrder.Priority.String()),
	)

	return domainOrder, nil
}

// ToDomainList translates a slice of legacy ERP orders into domain orders
func (t *OrderTranslator) ToDomainList(erpOrders []*facade.ERPOrderData) ([]*order.Order, error) {
	result := make([]*order.Order, 0, len(erpOrders))
	for _, erpOrder := range erpOrders {
		domainOrder, err := t.ToDomain(erpOrder)
		if err != nil {
			logger.Warn("Failed to translate order, skipping",
				zap.String("legacy_order_no", erpOrder.LegacyOrderNo),
				zap.Error(err),
			)
			continue // Log and skip bad records rather than failing the entire list
		}
		result = append(result, domainOrder)
	}
	return result, nil
}

// ToERPCreateData translates a domain create request into ERP-compatible data.
// This is the reverse translation — from domain → legacy.
func (t *OrderTranslator) ToERPCreateData(
	customerLegacyNo string,
	items []order.OrderItem,
	shippingAddress order.Address,
	priority order.Priority,
	currency string,
) (*facade.ERPCreateOrderData, error) {

	// Translate domain Priority → legacy priority code
	legacyPriority, err := t.translatePriorityToLegacy(priority)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrTranslation, "failed to translate priority to legacy", err)
	}

	// Translate domain OrderItems → legacy line items
	legacyLineItems := make([]facade.ERPLineItemData, 0, len(items))
	for _, item := range items {
		// Convert kg weight to lbs for the legacy system
		weightLbs := item.WeightKg * 2.20462

		legacyLineItems = append(legacyLineItems, facade.ERPLineItemData{
			PartNumber:  item.SKU,
			Description: item.Name,
			Quantity:    item.Quantity,
			UnitPrice:   float64(item.UnitPrice.AmountCents),
			TotalPrice:  float64(item.TotalPrice.AmountCents),
			WeightLbs:   weightLbs,
			Barcode:     item.Barcode,
		})
	}

	return &facade.ERPCreateOrderData{
		CustomerNo:   customerLegacyNo,
		PriorityCode: legacyPriority,
		ShippingAddress: facade.ERPAddressData{
			Line1:       shippingAddress.Line1,
			Line2:       shippingAddress.Line2,
			City:        shippingAddress.City,
			State:       shippingAddress.State,
			PostalCode:  shippingAddress.PostalCode,
			CountryCode: shippingAddress.CountryCode,
		},
		Currency:  currency,
		LineItems: legacyLineItems,
	}, nil
}

// translateStatus converts a legacy status code to a domain Status.
// This is where the "translation dictionary" lives — the mapping from
// the legacy world's numeric codes to our domain's expressive language.
func (t *OrderTranslator) translateStatus(legacyStatus int) (order.Status, error) {
	statusMap := map[int]order.Status{
		legacy.LegacyStatusNew:        order.StatusPending,
		legacy.LegacyStatusProcessing: order.StatusProcessing,
		legacy.LegacyStatusShipped:    order.StatusShipped,
		legacy.LegacyStatusDelivered:  order.StatusDelivered,
		legacy.LegacyStatusCancelled:  order.StatusCancelled,
	}

	domainStatus, ok := statusMap[legacyStatus]
	if !ok {
		return "", pkgerrors.New(pkgerrors.ErrTranslation,
			fmt.Sprintf("unknown legacy status code: %d", legacyStatus))
	}
	return domainStatus, nil
}

// translatePriority converts a legacy priority code to a domain Priority
func (t *OrderTranslator) translatePriority(legacyPriority int) (order.Priority, error) {
	priorityMap := map[int]order.Priority{
		legacy.LegacyPriorityNormal:    order.PriorityStandard,
		legacy.LegacyPriorityExpress:   order.PriorityExpress,
		legacy.LegacyPriorityOvernight: order.PriorityOvernight,
	}

	domainPriority, ok := priorityMap[legacyPriority]
	if !ok {
		// Default to standard priority for unknown codes
		logger.Warn("Unknown legacy priority code, defaulting to STANDARD",
			zap.Int("legacy_priority", legacyPriority))
		return order.PriorityStandard, nil
	}
	return domainPriority, nil
}

// translatePriorityToLegacy converts a domain Priority to a legacy priority code
func (t *OrderTranslator) translatePriorityToLegacy(priority order.Priority) (int, error) {
	priorityMap := map[order.Priority]int{
		order.PriorityStandard:  legacy.LegacyPriorityNormal,
		order.PriorityExpress:   legacy.LegacyPriorityExpress,
		order.PriorityOvernight: legacy.LegacyPriorityOvernight,
	}

	code, ok := priorityMap[priority]
	if !ok {
		return 0, pkgerrors.New(pkgerrors.ErrTranslation,
			fmt.Sprintf("unknown domain priority: %s", priority))
	}
	return code, nil
}

// translateLineItems converts legacy line items to domain OrderItems.
// Note the semantic shift: "part numbers" become "products" with "SKUs"
func (t *OrderTranslator) translateLineItems(
	legacyItems []legacy.LegacyLineItem,
	currency string,
) ([]order.OrderItem, error) {

	items := make([]order.OrderItem, 0, len(legacyItems))

	for _, legacyItem := range legacyItems {
		// Legacy stores price in cents as float64
		unitPrice, err := order.NewMoney(int64(legacyItem.UntPrc), currency)
		if err != nil {
			return nil, fmt.Errorf("failed to translate unit price for item %s: %w",
				legacyItem.PrtNo, err)
		}

		totalPrice, err := order.NewMoney(int64(legacyItem.LinAmt), currency)
		if err != nil {
			return nil, fmt.Errorf("failed to translate total price for item %s: %w",
				legacyItem.PrtNo, err)
		}

		// Convert lbs to kg for our domain model
		weightKg := legacyItem.WgtLbs * 0.453592

		items = append(items, order.OrderItem{
			SKU:        legacyItem.PrtNo,   // "PrtNo" (part number) → "SKU"
			Name:       legacyItem.PrtDesc, // "PrtDesc" → "Name"
			Quantity:   legacyItem.Qty,
			UnitPrice:  unitPrice,
			TotalPrice: totalPrice,
			WeightKg:   weightKg,
			Barcode:    legacyItem.UPC,
		})
	}

	return items, nil
}

// translateTimestamp converts a Unix epoch string to a time.Time
func (t *OrderTranslator) translateTimestamp(epochStr string) (time.Time, error) {
	if epochStr == "" {
		return time.Time{}, fmt.Errorf("empty timestamp string")
	}

	epoch, err := strconv.ParseInt(epochStr, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse epoch string '%s': %w", epochStr, err)
	}

	return time.Unix(epoch, 0), nil
}
