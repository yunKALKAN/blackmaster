package blockchain

import (
	"github.com/mucize/mios/internal/platform/metrics"
)

const (
	// MetricRPCLatency RPC çağrı gecikmesi
	MetricRPCLatency = "blockchain_rpc_latency"

	// MetricRPCFailures RPC hata sayısı
	MetricRPCFailures = "blockchain_rpc_failures"

	// MetricRPCRetries RPC retry sayısı
	MetricRPCRetries = "blockchain_rpc_retries"

	// MetricBlockHeight Block height değeri
	MetricBlockHeight = "blockchain_block_height"

	// MetricLastSlot Son slot değeri
	MetricLastSlot = "blockchain_last_slot"

	// MetricHealthCheckFailures Sağlık kontrolü hataları
	MetricHealthCheckFailures = "blockchain_health_check_failures"

	// MetricHealthCheckSuccess Sağlık kontrolü başarısı
	MetricHealthCheckSuccess = "blockchain_health_check_success"
)

// BlockchainMetrics blockchain metrikleri
type BlockchainMetrics struct {
	metrics *metrics.Metrics
}

// NewMetrics yeni blockchain metrikleri oluşturur
func NewMetrics(m *metrics.Metrics) *BlockchainMetrics {
	return &BlockchainMetrics{
		metrics: m,
	}
}

// RecordRPCLatency RPC çağrı gecikmesini kaydeder
func (bm *BlockchainMetrics) RecordRPCLatency(latency float64) {
	bm.metrics.Gauge(MetricRPCLatency).Set(latency)
}

// IncrementRPCFailures RPC hata sayısını artırır
func (bm *BlockchainMetrics) IncrementRPCFailures() {
	bm.metrics.Counter(MetricRPCFailures).Inc()
}

// IncrementRPCRetries RPC retry sayısını artırır
func (bm *BlockchainMetrics) IncrementRPCRetries() {
	bm.metrics.Counter(MetricRPCRetries).Inc()
}

// SetBlockHeight Block height değerini ayarlar
func (bm *BlockchainMetrics) SetBlockHeight(height float64) {
	bm.metrics.Gauge(MetricBlockHeight).Set(height)
}

// SetLastSlot Son slot değerini ayarlar
func (bm *BlockchainMetrics) SetLastSlot(slot float64) {
	bm.metrics.Gauge(MetricLastSlot).Set(slot)
}

// IncrementHealthCheckFailures Sağlık kontrolü hatalarını artırır
func (bm *BlockchainMetrics) IncrementHealthCheckFailures() {
	bm.metrics.Counter(MetricHealthCheckFailures).Inc()
}

// IncrementHealthCheckSuccess Sağlık kontrolü başarılarını artırır
func (bm *BlockchainMetrics) IncrementHealthCheckSuccess() {
	bm.metrics.Counter(MetricHealthCheckSuccess).Inc()
}
