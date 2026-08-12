package blockchain

import (
	"context"
	"testing"

	"github.com/mucize/mios/internal/platform/metrics"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		metrics *BlockchainMetrics
		wantErr bool
	}{
		{
			name: "geçerli config",
			config: &Config{
				RPCURL:  "https://api.devnet.solana.com",
				Network: "devnet",
				Timeout: 30,
			},
			metrics: nil,
			wantErr: false,
		},
		{
			name:    "nil config",
			config:  nil,
			metrics: nil,
			wantErr: true,
		},
		{
			name: "boş RPC URL",
			config: &Config{
				RPCURL:  "",
				Network: "devnet",
				Timeout: 30,
			},
			metrics: nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config, tt.metrics)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("NewClient() client nil olmamalı")
			}
		})
	}
}

func TestClient_Name(t *testing.T) {
	config := &Config{
		RPCURL:  "https://api.devnet.solana.com",
		Network: "devnet",
		Timeout: 30,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	name := client.Name()
	if name != "Solana" {
		t.Errorf("Name() = %v, want Solana", name)
	}
}

func TestClient_Network(t *testing.T) {
	config := &Config{
		RPCURL:  "https://api.devnet.solana.com",
		Network: "devnet",
		Timeout: 30,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	network := client.Network()
	if network != "devnet" {
		t.Errorf("Network() = %v, want devnet", network)
	}
}

func TestNewMetrics(t *testing.T) {
	m := metrics.New()
	bm := NewMetrics(m)

	if bm == nil {
		t.Error("NewMetrics() nil döndürdü")
	}

	if bm.metrics == nil {
		t.Error("NewMetrics() metrics alanı nil")
	}
}

func TestBlockchainMetrics_RecordRPCLatency(t *testing.T) {
	m := metrics.New()
	bm := NewMetrics(m)

	bm.RecordRPCLatency(0.5)

	latency := bm.metrics.Gauge(MetricRPCLatency).Value()
	if latency != 0.5 {
		t.Errorf("RecordRPCLatency() = %v, want 0.5", latency)
	}
}

func TestBlockchainMetrics_IncrementRPCFailures(t *testing.T) {
	m := metrics.New()
	bm := NewMetrics(m)

	bm.IncrementRPCFailures()
	bm.IncrementRPCFailures()

	failures := bm.metrics.Counter(MetricRPCFailures).Value()
	if failures != 2 {
		t.Errorf("IncrementRPCFailures() = %v, want 2", failures)
	}
}

func TestBlockchainMetrics_SetBlockHeight(t *testing.T) {
	m := metrics.New()
	bm := NewMetrics(m)

	bm.SetBlockHeight(12345.0)

	height := bm.metrics.Gauge(MetricBlockHeight).Value()
	if height != 12345.0 {
		t.Errorf("SetBlockHeight() = %v, want 12345.0", height)
	}
}

func TestLogWithContext(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name     string
		msg      string
		chain    string
		network  string
		rpc      string
		expected string
	}{
		{
			name:     "tüm parametreler",
			msg:      "test mesajı",
			chain:    "Solana",
			network:  "devnet",
			rpc:      "https://api.devnet.solana.com",
			expected: "test mesajı | chain=Solana network=devnet rpc=https://api.devnet.solana.com",
		},
		{
			name:     "sadece chain",
			msg:      "test mesajı",
			chain:    "Solana",
			network:  "",
			rpc:      "",
			expected: "test mesajı | chain=Solana",
		},
		{
			name:     "hiçbir parametre",
			msg:      "test mesajı",
			chain:    "",
			network:  "",
			rpc:      "",
			expected: "test mesajı",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := logWithContext(ctx, tt.msg, tt.chain, tt.network, tt.rpc)
			if result != tt.expected {
				t.Errorf("logWithContext() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestClient_Balance(t *testing.T) {
	config := &Config{
		RPCURL:  "https://api.devnet.solana.com",
		Network: "devnet",
		Timeout: 30,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx := context.Background()
	_, err = client.Balance(ctx, "test_address")
	if err == nil {
		t.Error("Balance() henüz implement edilmedi, hata döndürmeli")
	}
}

func TestClient_Account(t *testing.T) {
	config := &Config{
		RPCURL:  "https://api.devnet.solana.com",
		Network: "devnet",
		Timeout: 30,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx := context.Background()
	_, err = client.Account(ctx, "test_address")
	if err == nil {
		t.Error("Account() henüz implement edilmedi, hata döndürmeli")
	}
}

func TestClient_Program(t *testing.T) {
	config := &Config{
		RPCURL:  "https://api.devnet.solana.com",
		Network: "devnet",
		Timeout: 30,
	}

	client, err := NewClient(config, nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx := context.Background()
	_, err = client.Program(ctx, "test_program_id")
	if err == nil {
		t.Error("Program() henüz implement edilmedi, hata döndürmeli")
	}
}
