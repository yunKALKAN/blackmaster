package blockchain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mucize/mios/internal/logger"
)

// RPCClient Solana RPC istemcisi
type RPCClient struct {
	rpcURL string
	client *http.Client
	logger *logger.Logger
}

// NewRPCClient yeni bir RPC istemcisi oluşturur
func NewRPCClient(rpcURL string) (*RPCClient, error) {
	if rpcURL == "" {
		return nil, ErrInvalidConfig
	}

	return &RPCClient{
		rpcURL: rpcURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger.Get(),
	}, nil
}

// Ping RPC bağlantısını test eder
func (r *RPCClient) Ping(ctx context.Context) error {
	_, err := r.GetSlot(ctx)
	return err
}

// GetSlot mevcut slot numarasını döndürür
func (r *RPCClient) GetSlot(ctx context.Context) (uint64, error) {
	result, err := r.call(ctx, "getSlot", []any{})
	if err != nil {
		return 0, err
	}

	slot, ok := result.(float64)
	if !ok {
		return 0, fmt.Errorf("geçersiz slot formatı")
	}

	return uint64(slot), nil
}

// GetBlockHeight mevcut block height'ı döndürür
func (r *RPCClient) GetBlockHeight(ctx context.Context) (uint64, error) {
	result, err := r.call(ctx, "getBlockHeight", []any{})
	if err != nil {
		return 0, err
	}

	height, ok := result.(float64)
	if !ok {
		return 0, fmt.Errorf("geçersiz block height formatı")
	}

	return uint64(height), nil
}

// GetVersion node versiyonunu döndürür
func (r *RPCClient) GetVersion(ctx context.Context) (string, error) {
	result, err := r.call(ctx, "getVersion", []any{})
	if err != nil {
		return "", err
	}

	// Sonuç map formatında gelebilir
	if resultMap, ok := result.(map[string]any); ok {
		if solanaCore, ok := resultMap["solana-core"].(string); ok {
			return solanaCore, nil
		}
	}

	return "unknown", nil
}

// GetGenesisHash genesis hash'ını döndürür
func (r *RPCClient) GetGenesisHash(ctx context.Context) (string, error) {
	result, err := r.call(ctx, "getGenesisHash", []any{})
	if err != nil {
		return "", err
	}

	if hash, ok := result.(string); ok {
		return hash, nil
	}

	return "", fmt.Errorf("geçersiz genesis hash formatı")
}

// call genel RPC çağrısı yapar
func (r *RPCClient) call(ctx context.Context, method string, params []any) (any, error) {
	r.logger.Info(fmt.Sprintf("RPC çağrısı: %s", method))

	// JSON-RPC request formatı
	request := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	}

	// JSON encode
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("JSON encode hatası: %w", err)
	}

	// HTTP request oluştur
	req, err := http.NewRequestWithContext(ctx, "POST", r.rpcURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("request oluşturma hatası: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Response al
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("RPC hatası: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RPC hata kodu: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("response okuma hatası: %w", err)
	}

	r.logger.Info(fmt.Sprintf("RPC response: %s", string(body)))

	// JSON decode
	var response map[string]any
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSON decode hatası: %w", err)
	}

	// Error kontrolü
	if errorMsg, ok := response["error"]; ok {
		return nil, fmt.Errorf("RPC error: %v", errorMsg)
	}

	// Result'u al
	result, ok := response["result"]
	if !ok {
		return nil, fmt.Errorf("RPC response'de result bulunamadı")
	}

	return result, nil
}

// Close RPC istemcisini kapatır
func (r *RPCClient) Close() error {
	r.logger.Info("RPC client kapatılıyor")
	// HTTP client'ın close metodu yok, sadece logluyoruz
	return nil
}