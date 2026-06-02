package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mjmichael73/go-acl-pattern/internal/application/service"
	pkgerrors "github.com/mjmichael73/go-acl-pattern/pkg/errors"
	"github.com/mjmichael73/go-acl-pattern/pkg/logger"
	"go.uber.org/zap"
)

// CreateOrderAPIRequest is the JSON body for the create order endpoint
type CreateOrderAPIRequest struct {
	CustomerID      string              `json:"customer_id" binding:"required"`
	ShippingAddress ShippingAddressJSON `json:"shipping_address" binding:"required"`
	Items           []OrderItemJSON     `json:"items" binding:"required,min=1"`
	Priority        string              `json:"priority" binding:"required"`
	Currency        string              `json:"currency"`
}

// ShippingAddressJSON is the JSON representation of an address
type ShippingAddressJSON struct {
	Line1       string `json:"line1" binding:"required"`
	Line2       string `json:"line2"`
	City        string `json:"city" binding:"required"`
	State       string `json:"state"`
	PostalCode  string `json:"postal_code" binding:"required"`
	CountryCode string `json:"country_code" binding:"required,len=2"`
}

// OrderItemJSON is the JSON representation of an order item
type OrderItemJSON struct {
	SKU       string  `json:"sku" binding:"required"`
	Name      string  `json:"name" binding:"required"`
	Quantity  int     `json:"quantity" binding:"required,min=1"`
	UnitPrice float64 `json:"unit_price" binding:"required,gt=0"`
	WeightKg  float64 `json:"weight_kg"`
	Barcode   string  `json:"barcode"`
}

// APIResponse is the standard envelope for all API responses
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError represents a structured API error response
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// OrderHandler handles HTTP requests for order operations
type OrderHandler struct {
	orderService *service.OrderService
}

// NewOrderHandler creates a new OrderHandler
func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// GetOrder godoc
// @Summary Get an order by legacy order number
// @Param order_no path string true "Legacy Order Number"
// @Success 200 {object} APIResponse
// @Router /api/v1/orders/{order_no} [get]
func (h *OrderHandler) GetOrder(c *gin.Context) {
	orderNo := c.Param("order_no")
	if orderNo == "" {
		c.JSON(http.StatusBadRequest, errorResponse(pkgerrors.ErrInvalidInput, "order number is required"))
		return
	}

	logger.Info("API: get order request", zap.String("order_no", orderNo))

	orderResp, err := h.orderService.GetOrder(c.Request.Context(), orderNo)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, APIResponse{Success: true, Data: orderResp})
}

// GetOrdersByCustomer retrieves all orders for a specific customer
func (h *OrderHandler) GetOrdersByCustomer(c *gin.Context) {
	customerID := c.Param("customer_id")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, errorResponse(pkgerrors.ErrInvalidInput, "customer ID is required"))
		return
	}

	logger.Info("API: get customer orders request", zap.String("customer_id", customerID))

	orders, err := h.orderService.GetOrdersByCustomer(c.Request.Context(), customerID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data: gin.H{
			"customer_id":  customerID,
			"total_orders": len(orders),
			"orders":       orders,
		},
	})
}

// CreateOrder creates a new order
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderAPIRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(pkgerrors.ErrInvalidInput,
			"invalid request body: "+err.Error()))
		return
	}

	logger.Info("API: create order request",
		zap.String("customer_id", req.CustomerID),
		zap.Int("item_count", len(req.Items)),
	)

	// Map API request to application service request
	serviceReq := &service.CreateOrderRequest{
		CustomerID: req.CustomerID,
		ShippingAddress: service.CreateOrderAddressRequest{
			Line1:       req.ShippingAddress.Line1,
			Line2:       req.ShippingAddress.Line2,
			City:        req.ShippingAddress.City,
			State:       req.ShippingAddress.State,
			PostalCode:  req.ShippingAddress.PostalCode,
			CountryCode: req.ShippingAddress.CountryCode,
		},
		Priority: req.Priority,
		Currency: req.Currency,
	}

	for _, item := range req.Items {
		serviceReq.Items = append(serviceReq.Items, service.CreateOrderItemRequest{
			SKU:       item.SKU,
			Name:      item.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
			WeightKg:  item.WeightKg,
			Barcode:   item.Barcode,
		})
	}

	orderResp, err := h.orderService.CreateOrder(c.Request.Context(), serviceReq)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, APIResponse{Success: true, Data: orderResp})
}

// HealthCheck handles health check requests
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "order-management-service",
		"version": "1.0.0",
	})
}

// handleError maps domain errors to appropriate HTTP responses
func (h *OrderHandler) handleError(c *gin.Context, err error) {
	logger.Error("API error occurred", zap.Error(err))

	if de, ok := err.(*pkgerrors.DomainError); ok {
		switch de.Code {
		case pkgerrors.ErrNotFound:
			c.JSON(http.StatusNotFound, errorResponse(de.Code, de.Message))
		case pkgerrors.ErrInvalidInput:
			c.JSON(http.StatusBadRequest, errorResponse(de.Code, de.Message))
		case pkgerrors.ErrExternalSystem:
			c.JSON(http.StatusBadGateway, errorResponse(de.Code, "external system error: "+de.Message))
		case pkgerrors.ErrTranslation:
			c.JSON(http.StatusInternalServerError, errorResponse(de.Code, "data translation error"))
		case pkgerrors.ErrUnauthorized:
			c.JSON(http.StatusUnauthorized, errorResponse(de.Code, de.Message))
		default:
			c.JSON(http.StatusInternalServerError, errorResponse(pkgerrors.ErrInternalServer, "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusInternalServerError, errorResponse(pkgerrors.ErrInternalServer, "an unexpected error occurred"))
}

func errorResponse(code pkgerrors.ErrorCode, message string) APIResponse {
	return APIResponse{
		Success: false,
		Error: &APIError{
			Code:    string(code),
			Message: message,
		},
	}
}
