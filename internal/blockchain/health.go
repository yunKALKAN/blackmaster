package blockchain

import (
	"context"
	"fmt"
	"time"

	"github.com/mucize/mios/internal/logger"
)

// HealthChecker sağlık kontrolü yapar
type HealthChecker struct {
	client  *Client
	logger  *logger.Logger
	metrics *BlockchainMetrics
}

// NewHealthChecker yeni bir sağlık kontrolü oluşturur
func NewHealthChecker(client *Client, metrics *BlockchainMetrics) *HealthChecker {
	return &HealthChecker{
		client:  client,
		logger:  logger.Get(),
		metrics: metrics,
	}
}

// Check sağlık kontrolü yapar
func (h *HealthChecker) Check(ctx context.Context) error {
	h.logger.Info("Blockchain sağlık kontrolü başlatılıyor")

	// Context ile timeout kontrolü
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Client health kontrolü
	if err := h.client.Health(ctx); err != nil {
		h.logger.Error(fmt.Sprintf("Sağlık kontrolü başarısız: %v", err))
		if h.metrics != nil {
			h.metrics.IncrementHealthCheckFailures()
		}
		return err
	}

	// Status kontrolü
	status, err := h.client.Status(ctx)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Durum kontrolü başarısız: %v", err))
		if h.metrics != nil {
			h.metrics.IncrementHealthCheckFailures()
		}
		return err
	}

	if !status.Healthy {
		h.logger.Error("Blockchain sağlıksız durumda")
		if h.metrics != nil {
			h.metrics.IncrementHealthCheckFailures()
		}
		return ErrHealthCheck
	}

	// Metrics kaydı
	if h.metrics != nil {
		h.metrics.IncrementHealthCheckSuccess()
	}

	// Detaylı sağlık kontrolü
	h.logger.Info(fmt.Sprintf("Blockchain sağlıklı: Slot=%d, BlockHeight=%d, GenesisHash=%s, Latency=%s, RPCStatus=%s",
		status.Slot, status.BlockHeight, status.GenesisHash, status.Latency, status.RPCStatus))

	return nil
}

// CheckWithRetry sağlık kontrolünü retry yapar
func (h *HealthChecker) CheckWithRetry(ctx context.Context, maxRetries int, retryInterval time.Duration) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			h.logger.Info(fmt.Sprintf("Retry denemesi: %d/%d", i, maxRetries))
			if h.metrics != nil {
				h.metrics.IncrementRPCRetries()
			}
			time.Sleep(retryInterval)
		}

		err := h.Check(ctx)
		if err == nil {
			return nil
		}

		lastErr = err
		h.logger.Error(fmt.Sprintf("Deneme %d başarısız: %v", i+1, err))
	}

	return fmt.Errorf("tüm retry denemeleri başarısız: %w", lastErr)
}

// GetHealthStatus sağlık durumunu detaylı döndürür
func (h *HealthChecker) GetHealthStatus(ctx context.Context) (*Status, error) {
	h.logger.Info("Detaylı sağlık durumu sorgulanıyor")

	status, err := h.client.Status(ctx)
	if err != nil {
		h.logger.Error(fmt.Sprintf("Durum alınamadı: %v", err))
		return nil, err
	}

	// Sağlık kontrolü
	if err := h.client.Health(ctx); err != nil {
		status.Healthy = false
	} else {
		status.Healthy = true
	}

	return status, nil
}
