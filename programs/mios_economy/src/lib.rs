use anchor_lang::prelude::*;

declare_id!("821R5hZT4cwvo2Q3dqrWY4Nj8zVhNi5Q6MHYhKBAKc56");

pub const MAX_SERVICE_HISTORY: usize = 10;
pub const MAX_SERVICE_ID_LEN: usize = 32;

#[program]
pub mod mios_economy {
    use super::*;

    /// Initialize the MIOS on-chain economy treasury and authority accounts.
    pub fn initialize_treasury(
        ctx: Context<InitializeTreasury>,
        wrapped_mzc_mint_address: Pubkey,
        wrapped_mzc_mint_decimals: u8,
    ) -> Result<()> {
        let treasury = &mut ctx.accounts.treasury;
        treasury.operator_authority = ctx.accounts.operator_authority.key();
        treasury.fee_treasury = ctx.accounts.fee_treasury.key();
        treasury.reward_vault = ctx.accounts.reward_vault.key();
        treasury.wrapped_mzc_mint = ctx.accounts.wrapped_mzc_mint.key();

        let authority = &mut ctx.accounts.operator_authority;
        authority.authority = ctx.accounts.operator.key();

        let fee_treasury = &mut ctx.accounts.fee_treasury;
        fee_treasury.authority = ctx.accounts.operator.key();
        fee_treasury.balance = 0;

        let reward_vault = &mut ctx.accounts.reward_vault;
        reward_vault.authority = ctx.accounts.operator.key();
        reward_vault.reward_pool = 0;
        reward_vault.distributed_amount = 0;

        let mint = &mut ctx.accounts.wrapped_mzc_mint;
        mint.mint = wrapped_mzc_mint_address;
        mint.decimals = wrapped_mzc_mint_decimals;

        msg!("MIOS treasury initialized at {}", treasury.key());
        Ok(())
    }

    /// Record a usage event for a user.
    pub fn record_usage(
        ctx: Context<RecordUsage>,
        service_id: String,
        usage_amount: u64,
        timestamp: i64,
    ) -> Result<()> {
        require!(
            service_id.len() <= MAX_SERVICE_ID_LEN,
            ErrorCode::ServiceIdTooLong
        );

        let usage = &mut ctx.accounts.user_usage;
        usage.user = ctx.accounts.user.key();
        usage.total_usage = usage
            .total_usage
            .checked_add(usage_amount)
            .ok_or(ErrorCode::ArithmeticOverflow)?;
        usage.last_action = timestamp;

        if usage.service_history.len() >= MAX_SERVICE_HISTORY {
            usage.service_history.remove(0);
        }

        usage.service_history.push(ServiceRecord {
            service_id,
            usage_amount,
            timestamp,
        });

        msg!("Usage recorded for {}", usage.user);
        Ok(())
    }

    /// Charge a fee from a user and credit the fee treasury.
    pub fn charge_fee(ctx: Context<ChargeFee>, service_id: String, amount: u64) -> Result<()> {
        require!(
            service_id.len() <= MAX_SERVICE_ID_LEN,
            ErrorCode::ServiceIdTooLong
        );
        require!(amount > 0, ErrorCode::InvalidAmount);

        let from = ctx.accounts.user.to_account_info();
        let to = ctx.accounts.fee_treasury.to_account_info();
        let system_program = ctx.accounts.system_program.to_account_info();

        let cpi_context = CpiContext::new(
            system_program,
            anchor_lang::system_program::Transfer { from, to },
        );
        anchor_lang::system_program::transfer(cpi_context, amount)?;

        let fee_treasury = &mut ctx.accounts.fee_treasury;
        fee_treasury.balance = fee_treasury
            .balance
            .checked_add(amount)
            .ok_or(ErrorCode::ArithmeticOverflow)?;

        msg!(
            "Fee charged: {} lamports for service {}",
            amount,
            service_id
        );
        Ok(())
    }

    /// Distribute a reward to a user from the reward vault.
    pub fn distribute_reward(ctx: Context<DistributeReward>, amount: u64) -> Result<()> {
        require!(amount > 0, ErrorCode::InvalidAmount);
        require!(
            ctx.accounts.operator_authority.authority == ctx.accounts.operator.key(),
            ErrorCode::Unauthorized
        );

        let reward_vault = &mut ctx.accounts.reward_vault;
        require!(
            reward_vault.reward_pool >= amount,
            ErrorCode::InsufficientRewardPool
        );

        let from = reward_vault.to_account_info();
        let to = ctx.accounts.user.to_account_info();
        let system_program = ctx.accounts.system_program.to_account_info();

        let seeds: &[&[u8]] = &[b"reward_vault"];
        let bump = ctx.bumps.reward_vault;
        let signer = &[&seeds[..], &[&[bump]]];
        let cpi_context = CpiContext::new_with_signer(
            system_program,
            anchor_lang::system_program::Transfer { from, to },
            signer,
        );
        anchor_lang::system_program::transfer(cpi_context, amount)?;

        reward_vault.reward_pool = reward_vault
            .reward_pool
            .checked_sub(amount)
            .ok_or(ErrorCode::ArithmeticOverflow)?;
        reward_vault.distributed_amount = reward_vault
            .distributed_amount
            .checked_add(amount)
            .ok_or(ErrorCode::ArithmeticOverflow)?;

        msg!("Reward distributed: {} lamports", amount);
        Ok(())
    }

    /// Claim a reward from the reward vault by a user.
    pub fn claim_reward(ctx: Context<ClaimReward>, amount: u64) -> Result<()> {
        require!(amount > 0, ErrorCode::InvalidAmount);

        let reward_vault = &mut ctx.accounts.reward_vault;
        require!(
            reward_vault.reward_pool >= amount,
            ErrorCode::InsufficientRewardPool
        );

        let from = reward_vault.to_account_info();
        let to = ctx.accounts.user.to_account_info();
        let system_program = ctx.accounts.system_program.to_account_info();

        let seeds: &[&[u8]] = &[b"reward_vault"];
        let bump = ctx.bumps.reward_vault;
        let signer = &[&seeds[..], &[&[bump]]];
        let cpi_context = CpiContext::new_with_signer(
            system_program,
            anchor_lang::system_program::Transfer { from, to },
            signer,
        );
        anchor_lang::system_program::transfer(cpi_context, amount)?;

        reward_vault.reward_pool = reward_vault
            .reward_pool
            .checked_sub(amount)
            .ok_or(ErrorCode::ArithmeticOverflow)?;
        reward_vault.distributed_amount = reward_vault
            .distributed_amount
            .checked_add(amount)
            .ok_or(ErrorCode::ArithmeticOverflow)?;

        msg!("Reward claimed: {} lamports", amount);
        Ok(())
    }
}

#[derive(Accounts)]
pub struct InitializeTreasury<'info> {
    #[account(mut)]
    pub operator: Signer<'info>,

    #[account(
        init,
        payer = operator,
        space = 8 + 32 * 4,
        seeds = [b"treasury"],
        bump
    )]
    pub treasury: Account<'info, TreasuryState>,

    #[account(
        init,
        payer = operator,
        space = 8 + 32,
        seeds = [b"operator_authority"],
        bump
    )]
    pub operator_authority: Account<'info, OperatorAuthority>,

    #[account(
        init,
        payer = operator,
        space = 8 + 32 + 8,
        seeds = [b"fee_treasury"],
        bump
    )]
    pub fee_treasury: Account<'info, FeeTreasury>,

    #[account(
        init,
        payer = operator,
        space = 8 + 32 + 8 + 8,
        seeds = [b"reward_vault"],
        bump
    )]
    pub reward_vault: Account<'info, RewardVault>,

    #[account(
        init,
        payer = operator,
        space = 8 + 32 + 1,
        seeds = [b"wrapped_mzc_mint"],
        bump
    )]
    pub wrapped_mzc_mint: Account<'info, WrappedMZCMint>,

    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(service_id: String, usage_amount: u64, timestamp: i64)]
pub struct RecordUsage<'info> {
    #[account(mut)]
    pub user: Signer<'info>,

    #[account(
        init_if_needed,
        payer = user,
        space = 8 + 32 + 8 + 8 + 4 + MAX_SERVICE_HISTORY * (4 + MAX_SERVICE_ID_LEN + 8 + 8),
        seeds = [b"usage", user.key().as_ref()],
        bump
    )]
    pub user_usage: Account<'info, UserUsageAccount>,

    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
#[instruction(service_id: String, amount: u64)]
pub struct ChargeFee<'info> {
    #[account(mut)]
    pub user: Signer<'info>,

    #[account(
        mut,
        seeds = [b"fee_treasury"],
        bump
    )]
    pub fee_treasury: Account<'info, FeeTreasury>,

    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
pub struct DistributeReward<'info> {
    #[account(mut)]
    pub operator: Signer<'info>,

    #[account(
        seeds = [b"operator_authority"],
        bump
    )]
    pub operator_authority: Account<'info, OperatorAuthority>,

    #[account(
        mut,
        seeds = [b"reward_vault"],
        bump
    )]
    pub reward_vault: Account<'info, RewardVault>,

    /// CHECK: reward recipient; only the lamport balance is updated.
    #[account(mut)]
    pub user: AccountInfo<'info>,

    pub system_program: Program<'info, System>,
}

#[derive(Accounts)]
pub struct ClaimReward<'info> {
    #[account(mut)]
    pub user: Signer<'info>,

    #[account(
        mut,
        seeds = [b"reward_vault"],
        bump
    )]
    pub reward_vault: Account<'info, RewardVault>,

    pub system_program: Program<'info, System>,
}

#[account]
pub struct TreasuryState {
    pub operator_authority: Pubkey,
    pub fee_treasury: Pubkey,
    pub reward_vault: Pubkey,
    pub wrapped_mzc_mint: Pubkey,
}

#[account]
pub struct OperatorAuthority {
    pub authority: Pubkey,
}

#[account]
pub struct FeeTreasury {
    pub authority: Pubkey,
    pub balance: u64,
}

#[account]
pub struct RewardVault {
    pub authority: Pubkey,
    pub reward_pool: u64,
    pub distributed_amount: u64,
}

#[account]
pub struct WrappedMZCMint {
    pub mint: Pubkey,
    pub decimals: u8,
}

#[account]
pub struct UserUsageAccount {
    pub user: Pubkey,
    pub total_usage: u64,
    pub last_action: i64,
    pub service_history: Vec<ServiceRecord>,
}

#[derive(Clone, AnchorSerialize, AnchorDeserialize)]
pub struct ServiceRecord {
    pub service_id: String,
    pub usage_amount: u64,
    pub timestamp: i64,
}

#[error_code]
pub enum ErrorCode {
    #[msg("Service ID exceeds maximum length")]
    ServiceIdTooLong,
    #[msg("Invalid amount")]
    InvalidAmount,
    #[msg("Unauthorized operator")]
    Unauthorized,
    #[msg("Insufficient reward pool")]
    InsufficientRewardPool,
    #[msg("Arithmetic overflow")]
    ArithmeticOverflow,
}
