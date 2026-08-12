package blockchain

import (
	"crypto/ed25519"
	"testing"

	"github.com/gagliardetto/solana-go"
)

const testProgramID = "821R5hZT4cwvo2Q3dqrWY4Nj8zVhNi5Q6MHYhKBAKc56"

func TestAnchorClient_PDASummary(t *testing.T) {
	c, err := NewAnchorClient(testProgramID, "")
	if err != nil {
		t.Fatalf("new anchor client: %v", err)
	}

	summary, err := c.PDASummary()
	if err != nil {
		t.Fatalf("pda summary: %v", err)
	}

	for _, name := range []string{"treasury", "operator_authority", "fee_treasury", "reward_vault", "wrapped_mzc_mint"} {
		addr, ok := summary[name]
		if !ok || addr == "" {
			t.Fatalf("missing pda: %s", name)
		}
		t.Logf("%s: %s", name, addr)
	}
}

func TestAnchorClient_BuildInitializeTreasury(t *testing.T) {
	c, err := NewAnchorClient(testProgramID, "")
	if err != nil {
		t.Fatalf("new anchor client: %v", err)
	}

	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	operator := solana.PrivateKey(priv)

	mint := solana.MustPublicKeyFromBase58("11111111111111111111111111111111")
	params := InitializeTreasuryParams{
		WrappedMZCMintAddress:  mint,
		WrappedMZCMintDecimals: 9,
	}

	ix, err := c.BuildInitializeTreasury(operator, params)
	if err != nil {
		t.Fatalf("build initialize treasury: %v", err)
	}

	if len(ix.Data) < 8 {
		t.Fatalf("instruction data too short: %d", len(ix.Data))
	}
	if len(ix.Accounts) != 7 {
		t.Fatalf("expected 7 accounts, got %d", len(ix.Accounts))
	}
}

func TestAnchorClient_BuildRecordUsage(t *testing.T) {
	c, err := NewAnchorClient(testProgramID, "")
	if err != nil {
		t.Fatalf("new anchor client: %v", err)
	}

	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	user := solana.PrivateKey(priv)

	params := RecordUsageParams{
		ServiceID:   "panel:mucizework",
		UsageAmount: 1,
		Timestamp:   1700000000,
	}

	ix, err := c.BuildRecordUsage(user, params)
	if err != nil {
		t.Fatalf("build record usage: %v", err)
	}
	if len(ix.Accounts) != 3 {
		t.Fatalf("expected 3 accounts, got %d", len(ix.Accounts))
	}
}

func TestAnchorClient_BuildChargeFee(t *testing.T) {
	c, err := NewAnchorClient(testProgramID, "")
	if err != nil {
		t.Fatalf("new anchor client: %v", err)
	}

	_, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	user := solana.PrivateKey(priv)

	params := ChargeFeeParams{
		ServiceID: "mzc:transfer",
		Amount:    250_000,
	}

	ix, err := c.BuildChargeFee(user, params)
	if err != nil {
		t.Fatalf("build charge fee: %v", err)
	}
	if len(ix.Accounts) != 3 {
		t.Fatalf("expected 3 accounts, got %d", len(ix.Accounts))
	}
}

func TestAnchorClient_BuildDistributeAndClaimReward(t *testing.T) {
	c, err := NewAnchorClient(testProgramID, "")
	if err != nil {
		t.Fatalf("new anchor client: %v", err)
	}

	_, opPriv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate operator key: %v", err)
	}
	operator := solana.PrivateKey(opPriv)

	_, userPriv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate user key: %v", err)
	}
	user := solana.PrivateKey(userPriv).PublicKey()

	params := RewardParams{Amount: 100_000}

	ix1, err := c.BuildDistributeReward(operator, user, params)
	if err != nil {
		t.Fatalf("build distribute reward: %v", err)
	}
	if len(ix1.Accounts) != 5 {
		t.Fatalf("expected 5 accounts for distribute, got %d", len(ix1.Accounts))
	}

	ix2, err := c.BuildClaimReward(solana.PrivateKey(userPriv), params)
	if err != nil {
		t.Fatalf("build claim reward: %v", err)
	}
	if len(ix2.Accounts) != 3 {
		t.Fatalf("expected 3 accounts for claim, got %d", len(ix2.Accounts))
	}
}
