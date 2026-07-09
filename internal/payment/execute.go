package payment

import (
	"fmt"

	"github.com/mucize/mios/internal/executor"
	"github.com/mucize/mios/internal/proposal"
)

// ExecuteService Payment execute servisi
type ExecuteService struct {
	proposalValidator *proposal.Validator
	executor          *executor.Executor
	reportGenerator   *executor.ReportGenerator
	walletRuntime     *executor.WalletRuntime
	blockchainAdapter *executor.BlockchainAdapter
}

// NewExecuteService yeni bir Execute servisi oluşturur
func NewExecuteService() *ExecuteService {
	walletRuntime := executor.NewWalletRuntime()
	walletRuntime.Load()
	
	blockchainAdapter := executor.NewBlockchainAdapter("devnet", "solana", "https://api.devnet.solana.com")
	
	return &ExecuteService{
		proposalValidator: proposal.NewValidator(),
		executor:          executor.NewExecutor(),
		reportGenerator:   executor.NewReportGenerator(),
		walletRuntime:     walletRuntime,
		blockchainAdapter: blockchainAdapter,
	}
}

// Execute Proposal'ı yürütür (native blockchain)
func (s *ExecuteService) Execute(prop *proposal.Proposal, broadcast bool) (*executor.ExecutionReport, error) {
	// Proposal doğrula
	if err := s.proposalValidator.Validate(prop); err != nil {
		return nil, fmt.Errorf("proposal doğrulama hatası: %w", err)
	}

	var execution *executor.Execution
	var err error
	
	if broadcast {
		// Native blockchain yürütmesi
		execution, err = s.executor.Execute(prop, s.walletRuntime, s.blockchainAdapter, broadcast)
		if err != nil {
			return nil, fmt.Errorf("native execution hatası: %w", err)
		}
	} else {
		// Dry-run (ExecuteFromRequest)
		request := &executor.ExecuteRequest{
			ProposalID:   prop.ProposalID,
			PlanID:       prop.SourcePlanID,
			Transactions: prop.PaymentCount,
			DryRun:       true,
		}
		
		execution, err = s.executor.ExecuteFromRequest(request)
		if err != nil {
			return nil, fmt.Errorf("execution hatası: %w", err)
		}
	}

	// Report oluştur
	report := s.reportGenerator.GenerateReport(execution)

	return report, nil
}