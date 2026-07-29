package blockchain

import (
	"context"
	"fmt"
	"time"

	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/logger"
)

// ContextKey context anahtarlarÃ„Â± iÃƒÂ§in type
type ContextKey string

const (
	ContextKeyChain   ContextKey = "chain"
	ContextKeyNetwork ContextKey = "network"
	ContextKeyRPC     ContextKey = "rpc"
)

// logWithContext context ile log mesajÃ„Â± oluÃ…Å¸turur
func logWithContext(ctx context.Context, msg string, chain, network, rpc string) string {
	contextInfo := ""
	if chain != "" {
		contextInfo += fmt.Sprintf(" chain=%s", chain)
	}
	if network != "" {
		contextInfo += fmt.Sprintf(" network=%s", network)
	}
	if rpc != "" {
		contextInfo += fmt.Sprintf(" rpc=%s", rpc)
	}

	if contextInfo != "" {
		return fmt.Sprintf("%s |%s", msg, contextInfo)
	}
	return msg
}

// Client blockchain istemcisi
type Client struct {
	config  *Config
	logger  *logger.Logger
	rpc     *RPCClient
	metrics *BlockchainMetrics
}

// NewClient yeni bir blockchain istemcisi oluÃ…Å¸turur
func NewClient(cfg *Config, metrics *BlockchainMetrics) (*Client, error) {
	if cfg == nil {
		return nil, ErrInvalidConfig
	}

	if cfg.RPCURL == "" {
		return nil, ErrInvalidConfig
	}

	log := logger.Get()

	rpcClient, err := NewRPCClient(cfg.RPCURL)
	if err != nil {
		log.Error(fmt.Sprintf("RPC client oluÃ…Å¸turma hatasÃ„Â±: %v", err))
		return nil, fmt.Errorf("%w: %v", ErrRPCConnection, err)
	}

	client := &Client{
		config:  cfg,
		logger:  log,
		rpc:     rpcClient,
		metrics: metrics,
	}

	log.Info(fmt.Sprintf("Blockchain client oluÃ…Å¸turuldu: %s", cfg.Network))

	return client, nil
}

// NewClientFromConfig config'den blockchain istemcisi oluÃ…Å¸turur
func NewClientFromConfig(cfg *config.Config, metrics *BlockchainMetrics) (*Client, error) {
	if cfg == nil {
		return nil, ErrInvalidConfig
	}

	// Control Plane'den config almasÃ„Â± gerekir (Sprint 24.4)
	// Ã…Âimdilik varsayÃ„Â±lan deÃ„Å¸erler kullanÃ„Â±yoruz
	blockchainCfg := &Config{
		RPCURL:  getRPCURLFromEnv(),
		Network: cfg.Env,
		Timeout: 30,
	}

	return NewClient(blockchainCfg, metrics)
}

// Name zincir adÃ„Â±nÃ„Â± dÃƒÂ¶ndÃƒÂ¼rÃƒÂ¼r (Chain interface implementasyonu)
func (c *Client) Name() string {
	return "Solana"
}

// Network aÃ„Å¸ adÃ„Â±nÃ„Â± dÃƒÂ¶ndÃƒÂ¼rÃƒÂ¼r (Chain interface implementasyonu)
func (c *Client) Network() string {
	return c.config.Network
}

// Health saÃ„Å¸lÃ„Â±k kontrolÃƒÂ¼ yapar (Chain interface implementasyonu)
func (c *Client) Health(ctx context.Context) error {
	c.logger.Info("Blockchain saÃ„Å¸lÃ„Â±k kontrolÃƒÂ¼ baÃ…Å¸latÃ„Â±ldÃ„Â±")

	// RPC baÃ„Å¸lantÃ„Â±sÃ„Â±nÃ„Â± test et
	if err := c.rpc.Ping(ctx); err != nil {
		c.logger.Error(fmt.Sprintf("SaÃ„Å¸lÃ„Â±k kontrolÃƒÂ¼ baÃ…Å¸arÃ„Â±sÃ„Â±z: %v", err))
		return fmt.Errorf("%w: %v", ErrHealthCheck, err)
	}

	c.logger.Info("Blockchain saÃ„Å¸lÃ„Â±k kontrolÃƒÂ¼ baÃ…Å¸arÃ„Â±lÃ„Â±")
	return nil
}

// Status durum bilgilerini dÃƒÂ¶ndÃƒÂ¼rÃƒÂ¼r (Chain interface implementasyonu)
func (c *Client) Status(ctx context.Context) (*Status, error) {
	chain := c.Name()
	network := c.Network()
	rpc := c.config.RPCURL

	msg := logWithContext(ctx, "Blockchain durumu sorgulanÃ„Â±yor", chain, network, rpc)
	c.logger.Info(msg)

	start := time.Now()

	slot, err := c.rpc.GetSlot(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Slot bilgisi alÃ„Â±namadÃ„Â±: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	blockHeight, err := c.rpc.GetBlockHeight(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Block height alÃ„Â±namadÃ„Â±: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	version, err := c.rpc.GetVersion(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Versiyon bilgisi alÃ„Â±namadÃ„Â±: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	genesisHash, err := c.rpc.GetGenesisHash(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Genesis hash alÃ„Â±namadÃ„Â±: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	latency := time.Since(start)
	latencySeconds := latency.Seconds()

	// Metrics kaydÃ„Â±
	if c.metrics != nil {
		c.metrics.RecordRPCLatency(latencySeconds)
		c.metrics.SetBlockHeight(float64(blockHeight))
		c.metrics.SetLastSlot(float64(slot))
	}

	status := &Status{
		Healthy:     true,
		Slot:        slot,
		BlockHeight: blockHeight,
		NodeVersion: version,
		Network:     c.config.Network,
		LastChecked: time.Now(),
		GenesisHash: genesisHash,
		Latency:     latency.String(),
		RPCStatus:   "up",
	}

	statusMsg := logWithContext(ctx, fmt.Sprintf("Blockchain durumu: Slot=%d, BlockHeight=%d, Version=%s, GenesisHash=%s, Latency=%s",
		slot, blockHeight, version, genesisHash, latency), chain, network, rpc)
	c.logger.Info(statusMsg)

	return status, nil
}

// Close istemci kaynaklarÃ„Â±nÃ„Â± serbest bÃ„Â±rakÃ„Â±r
func (c *Client) Close() error {
	c.logger.Info("Blockchain client kapatÃ„Â±lÃ„Â±yor")
	return c.rpc.Close()
}

// Balance hesap bakiyesini dÃƒÂ¶ndÃƒÂ¼rÃƒÂ¼r (Chain interface implementasyonu)
func (c *Client) Balance(ctx context.Context, address string) (*Balance, error) {
	c.logger.Info(fmt.Sprintf("Bakiye sorgulanÃ„Â±yor: %s", address))

	// TODO: Sprint 25'te implement edilecek
	return nil, fmt.Errorf("henÃƒÂ¼z implement edilmedi")
}

// Account hesap bilgilerini dÃƒÂ¶ndÃƒÂ¼rÃƒÂ¼r (Chain interface implementasyonu)
func (c *Client) Account(ctx context.Context, address string) (*Account, error) {
	c.logger.Info(fmt.Sprintf("Hesap bilgileri sorgulanÃ„Â±yor: %s", address))

	// TODO: Sprint 25'te implement edilecek
	return nil, fmt.Errorf("henÃƒÂ¼z implement edilmedi")
}

// Program program bilgilerini dÃƒÂ¶ndÃƒÂ¼rÃƒÂ¼r (Chain interface implementasyonu)
func (c *Client) Program(ctx context.Context, id string) (*Program, error) {
	c.logger.Info(fmt.Sprintf("Program bilgileri sorgulanÃ„Â±yor: %s", id))

	// TODO: Sprint 25'te implement edilecek
	return nil, fmt.Errorf("henÃƒÂ¼z implement edilmedi")
}

// getRPCURLFromEnv environment variable'dan RPC URL alÃ„Â±r
// Control Plane entegrasyonu (Sprint 24.4) ile deÃ„Å¸iÃ…Å¸tirilecek
func getRPCURLFromEnv() string {
	// Ã…Âimdilik varsayÃ„Â±lan devnet URL
	// Ã„Â°leride config veya environment variable'dan alÃ„Â±nacak
	return "https://api.devnet.solana.com"
}

func (c *Client) SendTransaction(ctx context.Context, encodedTx string) (string, error) {
	return c.rpc.SendTransaction(ctx, encodedTx)
}
