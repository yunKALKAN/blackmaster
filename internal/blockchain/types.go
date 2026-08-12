package blockchain

import (
	"context"
	"time"
)

// Status blockchain ağı durumunu temsil eder
type Status struct {
	Healthy     bool      `json:"healthy"`
	Slot        uint64    `json:"slot"`
	BlockHeight uint64    `json:"block_height"`
	NodeVersion string    `json:"node_version"`
	Network     string    `json:"network"`
	LastChecked time.Time `json:"last_checked"`
	GenesisHash string    `json:"genesis_hash"`
	Latency     string    `json:"latency"`
	RPCStatus   string    `json:"rpc_status"`
}

// Config blockchain modülü konfigürasyonu
type Config struct {
	RPCURL  string `json:"rpc_url"`
	Network string `json:"network"`
	Timeout int    `json:"timeout"`
}

// Chain blockchain adapter sözleşmesi
type Chain interface {
	Name() string
	Network() string

	Health(ctx context.Context) error
	Status(ctx context.Context) (*Status, error)

	Balance(ctx context.Context, address string) (*Balance, error)
	Account(ctx context.Context, address string) (*Account, error)
	Program(ctx context.Context, id string) (*Program, error)
}

// Balance gerçek zincir bakiyesi
type Balance struct {
	Address   string    `json:"address"`
	Lamports  uint64    `json:"lamports"`
	SOL       float64   `json:"sol"`
	Decimals  uint8     `json:"decimals"`
	Symbol    string    `json:"symbol"`
	LastSlot  uint64    `json:"last_slot,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Account hesap bilgisi
type Account struct {
	Address    string `json:"address"`
	Owner      string `json:"owner"`
	Executable bool   `json:"executable"`
	Lamports   uint64 `json:"lamports"`
	RentEpoch  uint64 `json:"rent_epoch"`
}

// Program program bilgisi
type Program struct {
	ID           string `json:"id"`
	Owner        string `json:"owner"`
	ProgramData  string `json:"program_data"`
	Authority    string `json:"authority"`
	LastDeployed uint64 `json:"last_deployed"`
	DataLength   uint64 `json:"data_length"`
}

// Wallet çalışma zamanı bilgisi
type Wallet struct {
	Address string `json:"address"`
	Public  string `json:"public"`
	Ready   bool   `json:"ready"`
}

// TransferRequest
type TransferRequest struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	AmountSOL float64 `json:"amount_sol"`
	Memo      string  `json:"memo,omitempty"`
	RequestID string  `json:"request_id"`
}

// TransferResult
type TransferResult struct {
	Signature   string    `json:"signature"`
	Slot        uint64    `json:"slot"`
	FeeLamports uint64    `json:"fee_lamports"`
	ExplorerURL string    `json:"explorer_url"`
	Confirmed   bool      `json:"confirmed"`
	ExecutedAt  time.Time `json:"executed_at"`
}

// Confirmation
type Confirmation struct {
	Signature string    `json:"signature"`
	Slot      uint64    `json:"slot"`
	Status    string    `json:"status"`
	Finalized bool      `json:"finalized"`
	Time      time.Time `json:"time"`
}

// GetTransactionResult getTransaction yanıtından çözümlenen transfer kanıtı
type GetTransactionResult struct {
	Slot        uint64   `json:"slot"`
	Fee         uint64   `json:"fee"`
	Err         any      `json:"err,omitempty"`
	Signatures  []string `json:"signatures"`
	Source      string   `json:"source"`
	Destination string   `json:"destination"`
	Lamports    uint64   `json:"lamports"`
}
