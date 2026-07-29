package blockchain

import "context"

// BlockchainClient blockchain istemcisi arayÃƒÆ’Ã‚Â¼zÃƒÆ’Ã‚Â¼
type BlockchainClient interface {
	// Health RPC baÃƒâ€Ã…Â¸lantÃƒâ€Ã‚Â±sÃƒâ€Ã‚Â±nÃƒâ€Ã‚Â± kontrol eder
	Health(ctx context.Context) error

	// GetSlot en son slot numarasÃƒâ€Ã‚Â±nÃƒâ€Ã‚Â± getirir
	GetSlot(ctx context.Context) (uint64, error)

	// GetBalance cÃƒÆ’Ã‚Â¼zdan bakiyesini getirir
	GetBalance(ctx context.Context, address string) (uint64, error)

	// GetAccount hesap detaylarÃƒâ€Ã‚Â±nÃƒâ€Ã‚Â± getirir
	GetAccount(ctx context.Context, address string) (*Account, error)

	// SendTransaction transaction broadcast eder
	SendTransaction(ctx context.Context, encodedTx string) (string, error)

	// Network aÃƒâ€Ã…Â¸ adÃƒâ€Ã‚Â±nÃƒâ€Ã‚Â± dÃƒÆ’Ã‚Â¶ndÃƒÆ’Ã‚Â¼rÃƒÆ’Ã‚Â¼r
	Network() string

	// Commitment commitment durumunu dÃƒÆ’Ã‚Â¶ndÃƒÆ’Ã‚Â¼rÃƒÆ’Ã‚Â¼r
	Commitment() bool
}
