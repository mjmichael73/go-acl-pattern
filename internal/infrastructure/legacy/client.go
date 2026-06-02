package legacy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	pkgerrors "github.com/yourusername/acl-pattern-demo/pkg/errors"
	"github.com/yourusername/acl-pattern-demo/pkg/logger"
	"go.uber.org/zap"
)

// ClientConfig holds the configuration for the legacy ERP client
type ClientConfig struct {
	BaseURL string
	Timeout time.Duration
	APIKey  string
}

// Client is the HTTP client for the legacy ERP system
type Client struct {
	httpClient *http.Client
	config     ClientConfig
}

// NewClient creates a new legacy ERP HTTP client
func NewClient(config ClientConfig) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		config: config,
	}
}

// GetOrder retrieves a single order from the legacy ERP system
func (c *Client) GetOrder(ctx context.Context, orderNo string) (*LegacyOrder, error) {
	logger.Info("Fetching order from legacy ERP", zap.String("order_no", orderNo))

	url := fmt.Sprintf("%s/api/v1/orders/%s", c.config.BaseURL, orderNo)
	resp, err := c.doRequest(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to fetch order from legacy ERP", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, pkgerrors.New(pkgerrors.ErrNotFound, fmt.Sprintf("order %s not found in legacy ERP", orderNo))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, pkgerrors.New(pkgerrors.ErrExternalSystem,
			fmt.Sprintf("legacy ERP returned unexpected status: %d", resp.StatusCode))
	}

	var legacyResp struct {
		RtnCd  int         `json:"rtn_cd"`
		RtnMsg string      `json:"rtn_msg"`
		Data   LegacyOrder `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&legacyResp); err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to decode legacy ERP response", err)
	}

	if legacyResp.RtnCd != 0 {
		return nil, pkgerrors.New(pkgerrors.ErrExternalSystem,
			fmt.Sprintf("legacy ERP error: %s", legacyResp.RtnMsg))
	}

	return &legacyResp.Data, nil
}

// ListOrdersByCustomer retrieves all orders for a customer from the legacy ERP system
func (c *Client) ListOrdersByCustomer(ctx context.Context, customerNo string) ([]LegacyOrder, error) {
	logger.Info("Listing orders from legacy ERP", zap.String("customer_no", customerNo))

	url := fmt.Sprintf("%s/api/v1/orders?cust_no=%s", c.config.BaseURL, customerNo)
	resp, err := c.doRequest(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to list orders from legacy ERP", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, pkgerrors.New(pkgerrors.ErrExternalSystem,
			fmt.Sprintf("legacy ERP returned unexpected status: %d", resp.StatusCode))
	}

	var legacyResp struct {
		RtnCd  int           `json:"rtn_cd"`
		RtnMsg string        `json:"rtn_msg"`
		Data   []LegacyOrder `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&legacyResp); err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to decode legacy ERP response", err)
	}

	return legacyResp.Data, nil
}

// CreateOrder creates a new order in the legacy ERP system
func (c *Client) CreateOrder(ctx context.Context, req *LegacyOrderRequest) (*LegacyOrder, error) {
	logger.Info("Creating order in legacy ERP", zap.String("customer_no", req.CustNo))

	url := fmt.Sprintf("%s/api/v1/orders", c.config.BaseURL)
	resp, err := c.doRequest(ctx, http.MethodPost, url, req)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to create order in legacy ERP", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, pkgerrors.New(pkgerrors.ErrExternalSystem,
			fmt.Sprintf("legacy ERP returned unexpected status: %d, body: %s", resp.StatusCode, string(body)))
	}

	var legacyResp struct {
		RtnCd  int         `json:"rtn_cd"`
		RtnMsg string      `json:"rtn_msg"`
		Data   LegacyOrder `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&legacyResp); err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to decode legacy ERP response", err)
	}

	if legacyResp.RtnCd != 0 {
		return nil, pkgerrors.New(pkgerrors.ErrExternalSystem,
			fmt.Sprintf("legacy ERP error: %s", legacyResp.RtnMsg))
	}

	return &legacyResp.Data, nil
}

// GetCustomer retrieves a customer from the legacy ERP system
func (c *Client) GetCustomer(ctx context.Context, customerNo string) (*LegacyCustomer, error) {
	logger.Info("Fetching customer from legacy ERP", zap.String("customer_no", customerNo))

	url := fmt.Sprintf("%s/api/v1/customers/%s", c.config.BaseURL, customerNo)
	resp, err := c.doRequest(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to fetch customer from legacy ERP", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, pkgerrors.New(pkgerrors.ErrNotFound, fmt.Sprintf("customer %s not found in legacy ERP", customerNo))
	}

	if resp.StatusCode != http.StatusOK {
		return nil, pkgerrors.New(pkgerrors.ErrExternalSystem,
			fmt.Sprintf("legacy ERP returned unexpected status: %d", resp.StatusCode))
	}

	var legacyResp struct {
		RtnCd  int            `json:"rtn_cd"`
		RtnMsg string         `json:"rtn_msg"`
		Data   LegacyCustomer `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&legacyResp); err != nil {
		return nil, pkgerrors.Wrap(pkgerrors.ErrExternalSystem, "failed to decode legacy ERP response", err)
	}

	return &legacyResp.Data, nil
}

// doRequest performs an HTTP request with authentication and logging
func (c *Client) doRequest(ctx context.Context, method, url string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-API-Key", c.config.APIKey)

	logger.Debug("Making request to legacy ERP",
		zap.String("method", method),
		zap.String("url", url),
	)

	return c.httpClient.Do(req)
}
