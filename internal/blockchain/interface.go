package blockchain

import "context"

// BlockchainClient blockchain istemcisi arayüzü
type BlockchainClient interface {
	// Health RPC bağlantısını kontrol eder
	Health(ctx context.Context) error
	
	// GetSlot en son slot numarasını getirir
	GetSlot(ctx context.Context) (uint64, error)
	
	// GetBalance cüzdan bakiyesini getirir
	GetBalance(ctx context.Context, address string) (uint64, error)
	
	// GetAccount hesap detaylarını getirir
	GetAccount(ctx context.Context, address string) (*Account, error)
	
	// Network ağ adını döndürür
	Network() string
	
	// Commitment commitment durumunu döndürür
	Commitment() bool
}