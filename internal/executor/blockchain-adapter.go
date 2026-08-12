package executor

import (
	"context"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/mucize/mios/internal/blockchain"
)

type BlockchainAdapter struct {
	network string
	chain   string
	rpcURL  string

	rpc    *blockchain.RPCClient
	signer *blockchain.Signer
}

type Transaction struct {
	From   string
	To     string
	Amount float64

	solanaTx *solana.Transaction

	Signature string
	TxID      string
	Slot      uint64
	Fee       float64

	ExplorerURL        string
	VerificationStatus string
}

func NewBlockchainAdapter(
	network string,
	chain string,
	rpcURL string,
) (*BlockchainAdapter, error) {

	rpcClient, err := blockchain.NewRPCClient(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("rpc client: %w", err)
	}

	signer, err := blockchain.NewSigner()
	if err != nil {
		return nil, fmt.Errorf("signer: %w", err)
	}

	return &BlockchainAdapter{
		network: network,
		chain:   chain,
		rpcURL:  rpcURL,
		rpc:     rpcClient,
		signer:  signer,
	}, nil
}

func (b *BlockchainAdapter) Build(
	from string,
	to string,
	amount float64,
) (*Transaction, error) {

	if from == "" {
		return nil, fmt.Errorf("sender missing")
	}

	if to == "" {
		return nil, fmt.Errorf("destination missing")
	}

	if from == to {
		return nil, fmt.Errorf("self-transfer not allowed")
	}

	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than zero")
	}

	hash, err :=
		b.rpc.GetLatestBlockhash(
			context.Background(),
		)

	if err != nil {
		return nil, err
	}

	fromKey, err :=
		solana.PublicKeyFromBase58(from)

	if err != nil {
		return nil, err
	}

	toKey, err :=
		solana.PublicKeyFromBase58(to)

	if err != nil {
		return nil, err
	}

	lamports :=
		uint64(amount * float64(solana.LAMPORTS_PER_SOL))

	data := make([]byte, 12)

	binary.LittleEndian.PutUint32(
		data[0:4],
		2,
	)

	binary.LittleEndian.PutUint64(
		data[4:12],
		lamports,
	)

	instruction :=
		solana.NewInstruction(
			solana.SystemProgramID,
			[]*solana.AccountMeta{
				solana.NewAccountMeta(fromKey, true, true),
				solana.NewAccountMeta(toKey, true, false),
			},
			data,
		)

	blockHash, err :=
		solana.HashFromBase58(hash)

	if err != nil {
		return nil, err
	}

	tx, err :=
		solana.NewTransaction(
			[]solana.Instruction{
				instruction,
			},
			blockHash,
			solana.TransactionPayer(fromKey),
		)

	if err != nil {
		return nil, err
	}

	return &Transaction{
		From:               from,
		To:                 to,
		Amount:             amount,
		solanaTx:           tx,
		Fee:                5000,
		VerificationStatus: "CREATED",
	}, nil
}

func (b *BlockchainAdapter) Sign(
	tx *Transaction,
) error {

	if tx == nil {
		return fmt.Errorf("transaction nil")
	}

	_, err :=
		tx.solanaTx.Sign(
			func(key solana.PublicKey) *solana.PrivateKey {

				private :=
					b.signer.PrivateKey()

				if private.PublicKey().Equals(key) {
					return &private
				}

				return nil
			},
		)

	if err != nil {
		return err
	}

	tx.Signature =
		tx.solanaTx.Signatures[0].String()

	tx.VerificationStatus = "SIGNED"

	return nil
}

func (b *BlockchainAdapter) Send(
	tx *Transaction,
) error {

	raw, err :=
		tx.solanaTx.ToBase64()

	if err != nil {
		return err
	}

	signature, err :=
		b.rpc.SendTransaction(
			context.Background(),
			raw,
		)

	if err != nil {
		return err
	}

	tx.TxID = signature
	tx.Signature = signature

	tx.ExplorerURL =
		"https://explorer.solana.com/tx/" + signature

	tx.VerificationStatus = "SUBMITTED"

	return nil
}

func (b *BlockchainAdapter) Confirm(
	tx *Transaction,
) error {

	if tx == nil {
		return fmt.Errorf("transaction nil")
	}

	if tx.TxID == "" {
		return fmt.Errorf("missing txid")
	}

	timeout :=
		time.After(
			45 * time.Second,
		)

	ticker :=
		time.NewTicker(
			2 * time.Second,
		)

	defer ticker.Stop()

	for {

		select {

		case <-timeout:

			return fmt.Errorf(
				"transaction finality timeout",
			)

		case <-ticker.C:

			status, slot, err := b.rpc.GetSignatureStatus(
				context.Background(),
				tx.TxID,
			)

			if err != nil {
				continue
			}

			if status == "finalized" {

				tx.Slot = slot

				tx.VerificationStatus = "FINALIZED"

				return nil
			}

		}

	}

}

func (b *BlockchainAdapter) ExecuteTransfer(
	from string,
	to string,
	amount float64,
) (*TransactionResult, error) {

	tx, err :=
		b.Build(
			from,
			to,
			amount,
		)

	if err != nil {
		return nil, err
	}

	if err = b.Sign(tx); err != nil {
		return nil, err
	}

	if err = b.Send(tx); err != nil {
		return nil, err
	}

	if err = b.Confirm(tx); err != nil {
		return nil, err
	}

	return &TransactionResult{

		Signature:          tx.Signature,
		TxID:               tx.TxID,
		Slot:               tx.Slot,
		Fee:                tx.Fee,
		ExplorerURL:        tx.ExplorerURL,
		VerificationStatus: tx.VerificationStatus,
	}, nil
}
