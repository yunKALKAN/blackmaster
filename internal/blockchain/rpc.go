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

// NewRPCClient yeni bir RPC istemcisi oluÅŸturur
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

// Ping RPC baÄŸlantÄ±sÄ±nÄ± test eder
func (r *RPCClient) Ping(ctx context.Context) error {
	_, err := r.GetSlot(ctx)
	return err
}

// GetSlot mevcut slot numarasÄ±nÄ± dÃ¶ndÃ¼rÃ¼r
func (r *RPCClient) GetSlot(ctx context.Context) (uint64, error) {
	result, err := r.call(ctx, "getSlot", []any{})
	if err != nil {
		return 0, err
	}

	slot, ok := result.(float64)
	if !ok {
		return 0, fmt.Errorf("geÃ§ersiz slot formatÄ±")
	}

	return uint64(slot), nil
}

// GetBlockHeight mevcut block height'Ä± dÃ¶ndÃ¼rÃ¼r
func (r *RPCClient) GetBlockHeight(ctx context.Context) (uint64, error) {
	result, err := r.call(ctx, "getBlockHeight", []any{})
	if err != nil {
		return 0, err
	}

	height, ok := result.(float64)
	if !ok {
		return 0, fmt.Errorf("geÃ§ersiz block height formatÄ±")
	}

	return uint64(height), nil
}

// GetVersion node versiyonunu dÃ¶ndÃ¼rÃ¼r
func (r *RPCClient) GetVersion(ctx context.Context) (string, error) {
	result, err := r.call(ctx, "getVersion", []any{})
	if err != nil {
		return "", err
	}

	// SonuÃ§ map formatÄ±nda gelebilir
	if resultMap, ok := result.(map[string]any); ok {
		if solanaCore, ok := resultMap["solana-core"].(string); ok {
			return solanaCore, nil
		}
	}

	return "unknown", nil
}

// GetGenesisHash genesis hash'Ä±nÄ± dÃ¶ndÃ¼rÃ¼r
func (r *RPCClient) GetGenesisHash(ctx context.Context) (string, error) {
	result, err := r.call(ctx, "getGenesisHash", []any{})
	if err != nil {
		return "", err
	}

	if hash, ok := result.(string); ok {
		return hash, nil
	}

	return "", fmt.Errorf("geÃ§ersiz genesis hash formatÄ±")
}

// call genel RPC Ã§aÄŸrÄ±sÄ± yapar
func (r *RPCClient) call(ctx context.Context, method string, params []any) (any, error) {
	r.logger.Info(fmt.Sprintf("RPC Ã§aÄŸrÄ±sÄ±: %s", method))

	// JSON-RPC request formatÄ±
	request := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	}

	// JSON encode
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("JSON encode hatasÄ±: %w", err)
	}

	// HTTP request oluÅŸtur
	req, err := http.NewRequestWithContext(ctx, "POST", r.rpcURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("request oluÅŸturma hatasÄ±: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Response al
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("RPC hatasÄ±: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RPC hata kodu: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("response okuma hatasÄ±: %w", err)
	}

	r.logger.Info(fmt.Sprintf("RPC response: %s", string(body)))

	// JSON decode
	var response map[string]any
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSON decode hatasÄ±: %w", err)
	}

	// Error kontrolÃ¼
	if errorMsg, ok := response["error"]; ok {
		return nil, fmt.Errorf("RPC error: %v", errorMsg)
	}

	// Result'u al
	result, ok := response["result"]
	if !ok {
		return nil, fmt.Errorf("RPC response'de result bulunamadÄ±")
	}

	return result, nil
}

// Close RPC istemcisini kapatÄ±r
func (r *RPCClient) Close() error {
	r.logger.Info("RPC client kapatÄ±lÄ±yor")
	// HTTP client'Ä±n close metodu yok, sadece logluyoruz
	return nil
}

func (r *RPCClient) SendTransaction(ctx context.Context, encodedTx string) (string, error) {

	result, err := r.call(
		ctx,
		"sendTransaction",
		[]any{
			encodedTx,
			map[string]any{
				"encoding":            "base64",
				"skipPreflight":       false,
				"preflightCommitment": "confirmed",
			},
		},
	)

	if err != nil {
		return "", err
	}

	signature, ok := result.(string)

	if !ok {
		return "", fmt.Errorf("invalid transaction signature format")
	}

	return signature, nil
}

func (r *RPCClient) GetLatestBlockhash(ctx context.Context) (string, error) {

	result, err := r.call(
		ctx,
		"getLatestBlockhash",
		[]any{},
	)

	if err != nil {
		return "", err
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		return "", fmt.Errorf("invalid blockhash response")
	}

	value, ok := resultMap["value"].(map[string]any)
	if !ok {
		return "", fmt.Errorf("blockhash value missing")
	}

	blockhash, ok := value["blockhash"].(string)
	if !ok {
		return "", fmt.Errorf("blockhash missing")
	}

	return blockhash, nil
}

func (r *RPCClient) GetSignatureStatus(ctx context.Context, signature string) (string, uint64, error) {

	for i := 0; i < 15; i++ {

		result, err := r.call(
			ctx,
			"getSignatureStatuses",
			[]any{
				[]string{signature},
			},
		)

		if err != nil {
			return "", 0, err
		}

		resultMap, ok := result.(map[string]any)
		if !ok {
			return "UNKNOWN", 0, nil
		}

		values, ok := resultMap["value"].([]any)

		if ok && len(values) > 0 && values[0] != nil {

			statusMap, ok := values[0].(map[string]any)

			if ok {

				if errValue, exists := statusMap["err"]; exists && errValue != nil {
					return "FAILED", 0, fmt.Errorf("transaction failed: %v", errValue)
				}

				var slot uint64
				if rawSlot, exists := statusMap["slot"].(float64); exists {
					slot = uint64(rawSlot)
				}

				if status, ok := statusMap["confirmationStatus"].(string); ok {
					return status, slot, nil
				}
			}
		}

		time.Sleep(2 * time.Second)
	}

	return "PENDING", 0, nil
}

func (r *RPCClient) GetBalance(ctx context.Context, address string) (uint64, error) {

	result, err := r.call(
		ctx,
		"getBalance",
		[]any{
			address,
			map[string]any{
				"commitment": "confirmed",
			},
		},
	)

	if err != nil {
		return 0, err
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		return 0, fmt.Errorf("invalid getBalance response")
	}

	value, ok := resultMap["value"].(float64)
	if !ok {
		return 0, fmt.Errorf("getBalance value missing")
	}

	return uint64(value), nil
}

func (r *RPCClient) GetTransaction(ctx context.Context, signature string) (*GetTransactionResult, error) {

	result, err := r.call(
		ctx,
		"getTransaction",
		[]any{
			signature,
			map[string]any{
				"encoding":                       "jsonParsed",
				"commitment":                     "finalized",
				"maxSupportedTransactionVersion": 0,
			},
		},
	)

	if err != nil {
		return nil, err
	}

	if result == nil {
		return nil, fmt.Errorf("transaction not found: %s", signature)
	}

	resultMap, ok := result.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid getTransaction response")
	}

	var slot uint64
	if rawSlot, ok := resultMap["slot"].(float64); ok {
		slot = uint64(rawSlot)
	}

	meta, ok := resultMap["meta"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("getTransaction meta missing")
	}

	if metaErr, exists := meta["err"]; exists && metaErr != nil {
		return nil, fmt.Errorf("transaction on-chain error: %v", metaErr)
	}

	var fee uint64
	if rawFee, ok := meta["fee"].(float64); ok {
		fee = uint64(rawFee)
	}

	transaction, ok := resultMap["transaction"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("getTransaction transaction missing")
	}

	rawSignatures, ok := transaction["signatures"].([]any)
	if !ok {
		return nil, fmt.Errorf("getTransaction signatures missing")
	}

	signatures := make([]string, 0, len(rawSignatures))
	for _, s := range rawSignatures {
		if str, ok := s.(string); ok {
			signatures = append(signatures, str)
		}
	}

	message, ok := transaction["message"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("getTransaction message missing")
	}

	rawInstructions, ok := message["instructions"].([]any)
	if !ok {
		return nil, fmt.Errorf("getTransaction instructions missing")
	}

	var source, destination string
	var lamports uint64
	found := false

	for _, rawInstr := range rawInstructions {

		instr, ok := rawInstr.(map[string]any)
		if !ok {
			continue
		}

		program, _ := instr["program"].(string)
		if program != "system" {
			continue
		}

		parsed, ok := instr["parsed"].(map[string]any)
		if !ok {
			continue
		}

		instrType, _ := parsed["type"].(string)
		if instrType != "transfer" {
			continue
		}

		info, ok := parsed["info"].(map[string]any)
		if !ok {
			continue
		}

		src, ok1 := info["source"].(string)
		dst, ok2 := info["destination"].(string)
		lam, ok3 := info["lamports"].(float64)

		if !ok1 || !ok2 || !ok3 {
			continue
		}

		source = src
		destination = dst
		lamports = uint64(lam)
		found = true
		break
	}

	if !found {
		return nil, fmt.Errorf("getTransaction did not find a SystemProgram transfer instruction")
	}

	return &GetTransactionResult{
		Slot:        slot,
		Fee:         fee,
		Signatures:  signatures,
		Source:      source,
		Destination: destination,
		Lamports:    lamports,
	}, nil
}
