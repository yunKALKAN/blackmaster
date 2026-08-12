package blockchain

import (
	"fmt"

	"github.com/gagliardetto/solana-go"
)

// InitializeTreasuryParams is the borsh payload for initialize_treasury.
type InitializeTreasuryParams struct {
	WrappedMZCMintAddress  solana.PublicKey `borsh:"wrapped_mzc_mint_address"`
	WrappedMZCMintDecimals uint8            `borsh:"wrapped_mzc_mint_decimals"`
}

// RecordUsageParams is the borsh payload for record_usage.
type RecordUsageParams struct {
	ServiceID   string `borsh:"service_id"`
	UsageAmount uint64 `borsh:"usage_amount"`
	Timestamp   int64  `borsh:"timestamp"`
}

// ChargeFeeParams is the borsh payload for charge_fee.
type ChargeFeeParams struct {
	ServiceID string `borsh:"service_id"`
	Amount    uint64 `borsh:"amount"`
}

// RewardParams is the borsh payload for distribute_reward and claim_reward.
type RewardParams struct {
	Amount uint64 `borsh:"amount"`
}

// MIOSProgramAccountName is the on-chain program ID used by MIOS.
const MIOSProgramAccountName = "mios_economy"

// BuildInitializeTreasury builds the initialize_treasury Anchor instruction.
func (c *AnchorClient) BuildInitializeTreasury(operator solana.PrivateKey, params InitializeTreasuryParams) (*AnchorInstruction, error) {
	operatorPub := operator.PublicKey()

	treasury, _, err := c.FindPDA([]byte("treasury"))
	if err != nil {
		return nil, err
	}
	operatorAuth, _, err := c.FindPDA([]byte("operator_authority"))
	if err != nil {
		return nil, err
	}
	feeTreasury, _, err := c.FindPDA([]byte("fee_treasury"))
	if err != nil {
		return nil, err
	}
	rewardVault, _, err := c.FindPDA([]byte("reward_vault"))
	if err != nil {
		return nil, err
	}
	wrappedMint, _, err := c.FindPDA([]byte("wrapped_mzc_mint"))
	if err != nil {
		return nil, err
	}

	data, err := buildData("initialize_treasury", params)
	if err != nil {
		return nil, err
	}

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(operatorPub, true, true),  // operator
		solana.NewAccountMeta(treasury, true, false),    // treasury
		solana.NewAccountMeta(operatorAuth, true, false), // operator_authority
		solana.NewAccountMeta(feeTreasury, true, false), // fee_treasury
		solana.NewAccountMeta(rewardVault, true, false), // reward_vault
		solana.NewAccountMeta(wrappedMint, true, false), // wrapped_mzc_mint
		solana.NewAccountMeta(solana.SystemProgramID, false, false), // system_program
	}

	return &AnchorInstruction{Name: "initialize_treasury", Accounts: accounts, Data: data}, nil
}

// BuildRecordUsage builds the record_usage instruction.
func (c *AnchorClient) BuildRecordUsage(user solana.PrivateKey, params RecordUsageParams) (*AnchorInstruction, error) {
	userPub := user.PublicKey()

	usage, _, err := c.FindPDA([]byte("usage"), userPub.Bytes())
	if err != nil {
		return nil, err
	}

	data, err := buildData("record_usage", params)
	if err != nil {
		return nil, err
	}

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(userPub, true, true), // user
		solana.NewAccountMeta(usage, true, false),  // user_usage
		solana.NewAccountMeta(solana.SystemProgramID, false, false), // system_program
	}

	return &AnchorInstruction{Name: "record_usage", Accounts: accounts, Data: data}, nil
}

// BuildChargeFee builds the charge_fee instruction.
func (c *AnchorClient) BuildChargeFee(user solana.PrivateKey, params ChargeFeeParams) (*AnchorInstruction, error) {
	userPub := user.PublicKey()

	feeTreasury, _, err := c.FindPDA([]byte("fee_treasury"))
	if err != nil {
		return nil, err
	}

	data, err := buildData("charge_fee", params)
	if err != nil {
		return nil, err
	}

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(userPub, true, true),     // user
		solana.NewAccountMeta(feeTreasury, true, false), // fee_treasury
		solana.NewAccountMeta(solana.SystemProgramID, false, false), // system_program
	}

	return &AnchorInstruction{Name: "charge_fee", Accounts: accounts, Data: data}, nil
}

// BuildDistributeReward builds the distribute_reward instruction.
func (c *AnchorClient) BuildDistributeReward(operator solana.PrivateKey, user solana.PublicKey, params RewardParams) (*AnchorInstruction, error) {
	operatorPub := operator.PublicKey()

	operatorAuth, _, err := c.FindPDA([]byte("operator_authority"))
	if err != nil {
		return nil, err
	}
	rewardVault, _, err := c.FindPDA([]byte("reward_vault"))
	if err != nil {
		return nil, err
	}

	data, err := buildData("distribute_reward", params)
	if err != nil {
		return nil, err
	}

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(operatorPub, true, true),  // operator
		solana.NewAccountMeta(operatorAuth, false, false), // operator_authority
		solana.NewAccountMeta(rewardVault, true, false),   // reward_vault
		solana.NewAccountMeta(user, true, false),          // user
		solana.NewAccountMeta(solana.SystemProgramID, false, false), // system_program
	}

	return &AnchorInstruction{Name: "distribute_reward", Accounts: accounts, Data: data}, nil
}

// BuildClaimReward builds the claim_reward instruction.
func (c *AnchorClient) BuildClaimReward(user solana.PrivateKey, params RewardParams) (*AnchorInstruction, error) {
	userPub := user.PublicKey()

	rewardVault, _, err := c.FindPDA([]byte("reward_vault"))
	if err != nil {
		return nil, err
	}

	data, err := buildData("claim_reward", params)
	if err != nil {
		return nil, err
	}

	accounts := []*solana.AccountMeta{
		solana.NewAccountMeta(userPub, true, true),     // user
		solana.NewAccountMeta(rewardVault, true, false), // reward_vault
		solana.NewAccountMeta(solana.SystemProgramID, false, false), // system_program
	}

	return &AnchorInstruction{Name: "claim_reward", Accounts: accounts, Data: data}, nil
}

// PDASummary returns the main PDA addresses derived from the program ID.
func (c *AnchorClient) PDASummary() (map[string]string, error) {
	pda := func(name string) (string, error) {
		pk, _, err := c.FindPDA([]byte(name))
		if err != nil {
			return "", err
		}
		return pk.String(), nil
	}

	out := make(map[string]string)
	for _, name := range []string{"treasury", "operator_authority", "fee_treasury", "reward_vault", "wrapped_mzc_mint"} {
		addr, err := pda(name)
		if err != nil {
			return nil, fmt.Errorf("pda %s: %w", name, err)
		}
		out[name] = addr
	}
	return out, nil
}
