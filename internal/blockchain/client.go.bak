package blockchain

import (
	"context"
	"fmt"
	"time"

	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/logger"
)

// ContextKey context anahtarları için type
type ContextKey string

const (
	ContextKeyChain   ContextKey = "chain"
	ContextKeyNetwork ContextKey = "network"
	ContextKeyRPC     ContextKey = "rpc"
)

// logWithContext context ile log mesajı oluşturur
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

// NewClient yeni bir blockchain istemcisi oluşturur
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
		log.Error(fmt.Sprintf("RPC client oluşturma hatası: %v", err))
		return nil, fmt.Errorf("%w: %v", ErrRPCConnection, err)
	}

	client := &Client{
		config:  cfg,
		logger:  log,
		rpc:     rpcClient,
		metrics: metrics,
	}

	log.Info(fmt.Sprintf("Blockchain client oluşturuldu: %s", cfg.Network))

	return client, nil
}

// NewClientFromConfig config'den blockchain istemcisi oluşturur
func NewClientFromConfig(cfg *config.Config, metrics *BlockchainMetrics) (*Client, error) {
	if cfg == nil {
		return nil, ErrInvalidConfig
	}

	// Control Plane'den config alması gerekir (Sprint 24.4)
	// Şimdilik varsayılan değerler kullanıyoruz
	blockchainCfg := &Config{
		RPCURL:  getRPCURLFromEnv(),
		Network: cfg.Env,
		Timeout: 30,
	}

	return NewClient(blockchainCfg, metrics)
}

// Name zincir adını döndürür (Chain interface implementasyonu)
func (c *Client) Name() string {
	return "Solana"
}

// Network ağ adını döndürür (Chain interface implementasyonu)
func (c *Client) Network() string {
	return c.config.Network
}

// Health sağlık kontrolü yapar (Chain interface implementasyonu)
func (c *Client) Health(ctx context.Context) error {
	c.logger.Info("Blockchain sağlık kontrolü başlatıldı")

	// RPC bağlantısını test et
	if err := c.rpc.Ping(ctx); err != nil {
		c.logger.Error(fmt.Sprintf("Sağlık kontrolü başarısız: %v", err))
		return fmt.Errorf("%w: %v", ErrHealthCheck, err)
	}

	c.logger.Info("Blockchain sağlık kontrolü başarılı")
	return nil
}

// Status durum bilgilerini döndürür (Chain interface implementasyonu)
func (c *Client) Status(ctx context.Context) (*Status, error) {
	chain := c.Name()
	network := c.Network()
	rpc := c.config.RPCURL

	msg := logWithContext(ctx, "Blockchain durumu sorgulanıyor", chain, network, rpc)
	c.logger.Info(msg)

	start := time.Now()

	slot, err := c.rpc.GetSlot(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Slot bilgisi alınamadı: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	blockHeight, err := c.rpc.GetBlockHeight(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Block height alınamadı: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	version, err := c.rpc.GetVersion(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Versiyon bilgisi alınamadı: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	genesisHash, err := c.rpc.GetGenesisHash(ctx)
	if err != nil {
		errMsg := logWithContext(ctx, fmt.Sprintf("Genesis hash alınamadı: %v", err), chain, network, rpc)
		c.logger.Error(errMsg)
		if c.metrics != nil {
			c.metrics.IncrementRPCFailures()
		}
		return nil, err
	}

	latency := time.Since(start)
	latencySeconds := latency.Seconds()

	// Metrics kaydı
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

// Close istemci kaynaklarını serbest bırakır
func (c *Client) Close() error {
	c.logger.Info("Blockchain client kapatılıyor")
	return c.rpc.Close()
}

// Balance hesap bakiyesini döndürür (Chain interface implementasyonu)
func (c *Client) Balance(ctx context.Context, address string) (*Balance, error) {
	c.logger.Info(fmt.Sprintf("Bakiye sorgulanıyor: %s", address))

	// TODO: Sprint 25'te implement edilecek
	return nil, fmt.Errorf("henüz implement edilmedi")
}

// Account hesap bilgilerini döndürür (Chain interface implementasyonu)
func (c *Client) Account(ctx context.Context, address string) (*Account, error) {
	c.logger.Info(fmt.Sprintf("Hesap bilgileri sorgulanıyor: %s", address))

	// TODO: Sprint 25'te implement edilecek
	return nil, fmt.Errorf("henüz implement edilmedi")
}

// Program program bilgilerini döndürür (Chain interface implementasyonu)
func (c *Client) Program(ctx context.Context, id string) (*Program, error) {
	c.logger.Info(fmt.Sprintf("Program bilgileri sorgulanıyor: %s", id))

	// TODO: Sprint 25'te implement edilecek
	return nil, fmt.Errorf("henüz implement edilmedi")
}

// getRPCURLFromEnv environment variable'dan RPC URL alır
// Control Plane entegrasyonu (Sprint 24.4) ile değiştirilecek
func getRPCURLFromEnv() string {
	// Şimdilik varsayılan devnet URL
	// İleride config veya environment variable'dan alınacak
	return "https://api.devnet.solana.com"
}