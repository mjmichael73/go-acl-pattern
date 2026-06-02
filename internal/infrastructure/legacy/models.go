package legacy

// LegacyOrder represents the raw order structure from the legacy ERP system.
// Field names are cryptic, types are inconsistent, and the model is denormalized.
type LegacyOrder struct {
	OrdNo     string           `json:"ord_no"`     // Order number (e.g., "ORD-00123")
	OrdDt     string           `json:"ord_dt"`     // Order date (format: "YYYYMMDD")
	OrdSts    int              `json:"ord_sts"`    // Status code: 1=New, 2=Processing, 3=Shipped, 4=Delivered, 9=Cancelled
	CustNo    string           `json:"cust_no"`    // Customer number
	CustNm    string           `json:"cust_nm"`    // Customer name
	CustEml   string           `json:"cust_eml"`   // Customer email
	ShpAddr1  string           `json:"shp_addr1"`  // Shipping address line 1
	ShpAddr2  string           `json:"shp_addr2"`  // Shipping address line 2
	ShpCity   string           `json:"shp_city"`   // Shipping city
	ShpSt     string           `json:"shp_st"`     // Shipping state
	ShpZip    string           `json:"shp_zip"`    // Shipping zip
	ShpCntry  string           `json:"shp_cntry"`  // Shipping country code (e.g., "US")
	TotAmt    float64          `json:"tot_amt"`    // Total amount in cents (e.g., 10050 = $100.50)
	TaxAmt    float64          `json:"tax_amt"`    // Tax amount in cents
	ShpAmt    float64          `json:"shp_amt"`    // Shipping amount in cents
	CurCd     string           `json:"cur_cd"`     // Currency code (e.g., "USD")
	LineItems []LegacyLineItem `json:"line_items"` // Order line items
	CrtTs     string           `json:"crt_ts"`     // Created timestamp (Unix epoch as string)
	UpdTs     string           `json:"upd_ts"`     // Updated timestamp (Unix epoch as string)
	IntnlFlg  int              `json:"intnl_flg"`  // International flag: 0=domestic, 1=international
	PriFlg    int              `json:"pri_flg"`    // Priority flag: 0=normal, 1=express, 2=overnight
}

// LegacyLineItem represents a line item in a legacy order
type LegacyLineItem struct {
	LineNo  int     `json:"line_no"`  // Line number
	PrtNo   string  `json:"prt_no"`   // Part number (their term for product SKU)
	PrtDesc string  `json:"prt_desc"` // Part description
	Qty     int     `json:"qty"`      // Quantity
	UntPrc  float64 `json:"unt_prc"`  // Unit price in cents
	LinAmt  float64 `json:"lin_amt"`  // Line amount in cents
	WgtLbs  float64 `json:"wgt_lbs"`  // Weight in pounds
	UPC     string  `json:"upc"`      // Universal Product Code
}

// LegacyCustomer represents a customer in the legacy system
type LegacyCustomer struct {
	CustNo    string  `json:"cust_no"`
	CustNm    string  `json:"cust_nm"`
	CustEml   string  `json:"cust_eml"`
	CustPh    string  `json:"cust_ph"`
	CustTypCd string  `json:"cust_typ_cd"` // "I" = Individual, "B" = Business
	ActvFlg   int     `json:"actv_flg"`    // 0 = inactive, 1 = active
	CrdtLmt   float64 `json:"crdt_lmt"`    // Credit limit in cents
	RegDt     string  `json:"reg_dt"`      // Registration date (YYYYMMDD)
}

// LegacyOrderRequest represents the request payload for creating an order
type LegacyOrderRequest struct {
	CustNo    string           `json:"cust_no"`
	PriFlg    int              `json:"pri_flg"`
	ShpAddr1  string           `json:"shp_addr1"`
	ShpAddr2  string           `json:"shp_addr2"`
	ShpCity   string           `json:"shp_city"`
	ShpSt     string           `json:"shp_st"`
	ShpZip    string           `json:"shp_zip"`
	ShpCntry  string           `json:"shp_cntry"`
	CurCd     string           `json:"cur_cd"`
	LineItems []LegacyLineItem `json:"line_items"`
}

// LegacyResponse is the generic API response wrapper from the legacy system
type LegacyResponse struct {
	RtnCd  int         `json:"rtn_cd"`  // Return code: 0 = success
	RtnMsg string      `json:"rtn_msg"` // Return message
	Data   interface{} `json:"data"`    // Response payload
}

// OrderStatus codes from the legacy system
const (
	LegacyStatusNew        = 1
	LegacyStatusProcessing = 2
	LegacyStatusShipped    = 3
	LegacyStatusDelivered  = 4
	LegacyStatusCancelled  = 9
)

// Priority codes from the legacy system
const (
	LegacyPriorityNormal    = 0
	LegacyPriorityExpress   = 1
	LegacyPriorityOvernight = 2
)
