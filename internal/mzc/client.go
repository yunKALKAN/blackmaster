// Package mzc is the MIOS Go client for the MZC_Core Polygon/FastAPI service.
// It does not contain a second MZC implementation; it only calls MZC_Core
// over HTTP and carries the same PaymentIntent correlation model.
package mzc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// PaymentRequest is the shared PaymentIntent correlation model for MZC.
type PaymentRequest struct {
	PaymentIntentID string `json:"payment_intent_id,omitempty"`
	WalletID        string `json:"wallet_id"`
	PanelID         string `json:"panel_id"`
	Asset           string `json:"asset"`
	ChainID         int    `json:"chain_id"`
	To              string `json:"to"`
	AmountMZC       string `json:"amount_mzc"`
}

// PaymentResponse is the shared MZC settlement result model.
type PaymentResponse struct {
	PaymentIntentID string                 `json:"payment_intent_id"`
	Status          string                 `json:"status"`
	TxHash          *string                `json:"tx_hash"`
	PanelID         string                 `json:"panel_id"`
	WalletID        string                 `json:"wallet_id"`
	Asset           string                 `json:"asset"`
	ChainID         int                    `json:"chain_id"`
	To              string                 `json:"to"`
	AmountMZC       string                 `json:"amount_mzc"`
	CreatedAt       time.Time              `json:"created_at"`
	Verification    map[string]interface{} `json:"verification,omitempty"`
}

// HealthResponse is the MZC health payload.
type HealthResponse map[string]interface{}

// RegistryResponse is the MZC panel/wallet registry payload.
type RegistryResponse map[string]interface{}

// BalanceResponse is the MZC balance payload.
type BalanceResponse struct {
	Address    string `json:"address"`
	Symbol     string `json:"symbol"`
	Decimals   int    `json:"decimals"`
	BalanceMZC string `json:"balance_mzc"`
}

// Client calls the MZC_Core HTTP API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates an MZC client. If baseURL is empty, MZC_CORE_URL env is used.
func NewClient(baseURL string) *Client {
	if baseURL == "" {
		baseURL = strings.TrimSpace(os.Getenv("MZC_CORE_URL"))
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *Client) url(path string) (string, error) {
	if c.baseURL == "" {
		return "", fmt.Errorf("MZC_CORE_URL is not configured")
	}
	return c.baseURL + path, nil
}

func (c *Client) do(ctx context.Context, method, path string, headers map[string]string, body []byte) (*http.Response, error) {
	u, err := c.url(path)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return c.httpClient.Do(req)
}

func decodeJSON(resp *http.Response, out interface{}) error {
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("mzc request failed: status %d: %s", resp.StatusCode, string(body))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Payment sends an atomic MZC payment request to MZC_Core.
// The PaymentIntentID is reused as the X-Request-ID idempotency header.
func (c *Client) Payment(ctx context.Context, req PaymentRequest) (*PaymentResponse, error) {
	if req.PaymentIntentID == "" {
		return nil, fmt.Errorf("PaymentIntentID is required for idempotency")
	}
	if req.WalletID == "" {
		return nil, fmt.Errorf("WalletID is required")
	}
	if req.PanelID == "" {
		return nil, fmt.Errorf("PanelID is required")
	}
	if req.AmountMZC == "" {
		return nil, fmt.Errorf("AmountMZC is required")
	}
	if req.To == "" {
		return nil, fmt.Errorf("To (recipient) is required")
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	headers := map[string]string{
		"X-Request-ID": req.PaymentIntentID,
	}

	resp, err := c.do(ctx, http.MethodPost, "/api/mzc/payment", headers, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out PaymentResponse
	if err := decodeJSON(resp, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Health calls the MZC health endpoint.
func (c *Client) Health(ctx context.Context) (*HealthResponse, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/mzc/health", nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out HealthResponse
	if err := decodeJSON(resp, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Registry calls the MZC registry endpoint.
func (c *Client) Registry(ctx context.Context) (*RegistryResponse, error) {
	resp, err := c.do(ctx, http.MethodGet, "/api/mzc/registry", nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out RegistryResponse
	if err := decodeJSON(resp, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Balance calls the MZC balance endpoint for an address.
func (c *Client) Balance(ctx context.Context, address string) (*BalanceResponse, error) {
	u, err := c.url("/api/mzc/balance/" + url.PathEscape(address))
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out BalanceResponse
	if err := decodeJSON(resp, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
