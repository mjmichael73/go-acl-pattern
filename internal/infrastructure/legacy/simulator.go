package legacy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// SimulatorServer simulates the legacy ERP system for testing purposes
type SimulatorServer struct {
	router    *gin.Engine
	orders    map[string]*LegacyOrder
	customers map[string]*LegacyCustomer
}

// NewSimulatorServer creates a new legacy ERP simulator
func NewSimulatorServer() *SimulatorServer {
	gin.SetMode(gin.ReleaseMode)
	s := &SimulatorServer{
		router:    gin.New(),
		orders:    make(map[string]*LegacyOrder),
		customers: make(map[string]*LegacyCustomer),
	}
	s.seedData()
	s.setupRoutes()
	return s
}

func (s *SimulatorServer) seedData() {
	// Seed some legacy customers
	s.customers["CUST-001"] = &LegacyCustomer{
		CustNo:    "CUST-001",
		CustNm:    "John Doe",
		CustEml:   "john.doe@example.com",
		CustPh:    "555-0101",
		CustTypCd: "I",
		ActvFlg:   1,
		CrdtLmt:   500000, // $5000.00
		RegDt:     "20200115",
	}

	s.customers["CUST-002"] = &LegacyCustomer{
		CustNo:    "CUST-002",
		CustNm:    "Acme Corporation",
		CustEml:   "orders@acme.com",
		CustPh:    "555-0202",
		CustTypCd: "B",
		ActvFlg:   1,
		CrdtLmt:   5000000, // $50,000.00
		RegDt:     "20180301",
	}

	// Seed some legacy orders
	s.orders["ORD-00001"] = &LegacyOrder{
		OrdNo:    "ORD-00001",
		OrdDt:    "20231015",
		OrdSts:   LegacyStatusDelivered,
		CustNo:   "CUST-001",
		CustNm:   "John Doe",
		CustEml:  "john.doe@example.com",
		ShpAddr1: "123 Main St",
		ShpAddr2: "Apt 4B",
		ShpCity:  "New York",
		ShpSt:    "NY",
		ShpZip:   "10001",
		ShpCntry: "US",
		TotAmt:   15099, // $150.99
		TaxAmt:   1299,  // $12.99
		ShpAmt:   999,   // $9.99
		CurCd:    "USD",
		IntnlFlg: 0,
		PriFlg:   LegacyPriorityNormal,
		CrtTs:    fmt.Sprintf("%d", time.Now().Add(-72*time.Hour).Unix()),
		UpdTs:    fmt.Sprintf("%d", time.Now().Add(-24*time.Hour).Unix()),
		LineItems: []LegacyLineItem{
			{
				LineNo:  1,
				PrtNo:   "SKU-A100",
				PrtDesc: "Wireless Keyboard",
				Qty:     1,
				UntPrc:  7999, // $79.99
				LinAmt:  7999,
				WgtLbs:  1.5,
				UPC:     "012345678901",
			},
			{
				LineNo:  2,
				PrtNo:   "SKU-B200",
				PrtDesc: "USB Mouse",
				Qty:     2,
				UntPrc:  2999, // $29.99
				LinAmt:  5998,
				WgtLbs:  0.5,
				UPC:     "012345678902",
			},
		},
	}
}

func (s *SimulatorServer) setupRoutes() {
	api := s.router.Group("/api/v1")
	{
		api.GET("/orders/:order_no", s.getOrder)
		api.GET("/orders", s.listOrders)
		api.POST("/orders", s.createOrder)
		api.GET("/customers/:customer_no", s.getCustomer)
	}
}

func (s *SimulatorServer) getOrder(c *gin.Context) {
	orderNo := c.Param("order_no")
	order, exists := s.orders[orderNo]
	if !exists {
		c.JSON(http.StatusNotFound, LegacyResponse{
			RtnCd:  404,
			RtnMsg: fmt.Sprintf("Order %s not found", orderNo),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rtn_cd":  0,
		"rtn_msg": "SUCCESS",
		"data":    order,
	})
}

func (s *SimulatorServer) listOrders(c *gin.Context) {
	custNo := c.Query("cust_no")
	var result []LegacyOrder

	for _, order := range s.orders {
		if custNo == "" || order.CustNo == custNo {
			result = append(result, *order)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"rtn_cd":  0,
		"rtn_msg": "SUCCESS",
		"data":    result,
	})
}

func (s *SimulatorServer) createOrder(c *gin.Context) {
	// Validate API key
	apiKey := c.GetHeader("X-API-Key")
	if apiKey != "legacy-secret-key" {
		c.JSON(http.StatusUnauthorized, LegacyResponse{
			RtnCd:  401,
			RtnMsg: "UNAUTHORIZED",
		})
		return
	}

	var req LegacyOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, LegacyResponse{
			RtnCd:  400,
			RtnMsg: fmt.Sprintf("Invalid request: %s", err.Error()),
		})
		return
	}

	// Generate order number
	orderNo := fmt.Sprintf("ORD-%05d", len(s.orders)+1)

	// Calculate totals from line items
	var totalAmt float64
	for _, item := range req.LineItems {
		totalAmt += item.LinAmt
	}
	taxAmt := totalAmt * 0.08 // 8% tax
	shpAmt := 999.0           // Flat $9.99 shipping

	// Look up customer info
	cust, exists := s.customers[req.CustNo]
	custNm := "Unknown Customer"
	custEml := ""
	if exists {
		custNm = cust.CustNm
		custEml = cust.CustEml
	}

	now := time.Now()
	order := &LegacyOrder{
		OrdNo:     orderNo,
		OrdDt:     now.Format("20060102"),
		OrdSts:    LegacyStatusNew,
		CustNo:    req.CustNo,
		CustNm:    custNm,
		CustEml:   custEml,
		ShpAddr1:  req.ShpAddr1,
		ShpAddr2:  req.ShpAddr2,
		ShpCity:   req.ShpCity,
		ShpSt:     req.ShpSt,
		ShpZip:    req.ShpZip,
		ShpCntry:  req.ShpCntry,
		TotAmt:    totalAmt + taxAmt + shpAmt,
		TaxAmt:    taxAmt,
		ShpAmt:    shpAmt,
		CurCd:     req.CurCd,
		PriFlg:    req.PriFlg,
		IntnlFlg:  boolToInt(strings.ToUpper(req.ShpCntry) != "US"),
		CrtTs:     fmt.Sprintf("%d", now.Unix()),
		UpdTs:     fmt.Sprintf("%d", now.Unix()),
		LineItems: req.LineItems,
	}

	s.orders[orderNo] = order

	// Simulate legacy response with some weird formatting
	respBody := map[string]interface{}{
		"rtn_cd":  0,
		"rtn_msg": "ORD-CREATED-OK",
		"data":    order,
	}

	respJSON, _ := json.Marshal(respBody)
	c.Data(http.StatusCreated, "application/json", respJSON)
}

func (s *SimulatorServer) getCustomer(c *gin.Context) {
	customerNo := c.Param("customer_no")
	customer, exists := s.customers[customerNo]
	if !exists {
		c.JSON(http.StatusNotFound, LegacyResponse{
			RtnCd:  404,
			RtnMsg: fmt.Sprintf("Customer %s not found", customerNo),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rtn_cd":  0,
		"rtn_msg": "SUCCESS",
		"data":    customer,
	})
}

func (s *SimulatorServer) Start(addr string) error {
	return s.router.Run(addr)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
