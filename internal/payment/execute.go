package payment

import (
	"fmt"

	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/executor"
	"github.com/mucize/mios/internal/proposal"
	"github.com/mucize/mios/internal/receipt"
	"github.com/mucize/mios/src/squads"
)

type ExecuteService struct {
	proposalValidator *proposal.Validator
	executor          *executor.Executor
	reportGenerator   *executor.ReportGenerator
	walletRuntime     *executor.WalletRuntime
	cfelWriter        *squads.CFELWriter
	receiptBuilder    receipt.Builder
	auditLedger       *executor.AuditLedger
}

func NewExecuteService() *ExecuteService {
	walletRuntime := executor.NewWalletRuntime()
	_ = walletRuntime.Load()

	return &ExecuteService{
		proposalValidator: proposal.NewValidator(),
		executor:          executor.NewExecutor(),
		reportGenerator:   executor.NewReportGenerator(),
		walletRuntime:     walletRuntime,
		cfelWriter:        squads.NewCFELWriter(),
		receiptBuilder:    receipt.NewBuilder(),
		auditLedger:       executor.NewAuditLedger(),
	}
}

func (s *ExecuteService) Execute(
	prop *proposal.Proposal,
	broadcast bool,
) (*executor.ExecutionReport, error) {

	if prop == nil {
		return nil, fmt.Errorf("proposal is nil")
	}

	if err := s.proposalValidator.Validate(prop); err != nil {
		return nil, fmt.Errorf("proposal validation failed: %w", err)
	}

	var execution *executor.Execution

	if broadcast {
		if err := config.ValidateNetwork(); err != nil {
			return nil, err
		}

		adapter, err := executor.NewBlockchainAdapter(
			config.GetNetwork(),
			"solana",
			config.GetRPCURL(),
		)
		if err != nil {
			return nil, fmt.Errorf("blockchain adapter: %w", err)
		}

		execution, err = s.executor.Execute(
			prop,
			s.walletRuntime,
			adapter,
			true,
		)
		if err != nil {
			return nil, fmt.Errorf("execution failed: %w", err)
		}

		if execution == nil {
			return nil, fmt.Errorf("execution result nil")
		}

		if execution.VerificationStatus == "VERIFIED" && execution.Signature != "" {
			record, err := s.cfelWriter.Write(
				squads.CFELInput{
					ProposalID:  prop.ProposalID,
					Signature:   execution.Signature,
					TxID:        execution.TxID,
					Slot:        execution.Slot,
					Network:     execution.Network,
					Destination: execution.Destination,
					Amount:      execution.Amount,
					Fee:         execution.Fee,
					Status:      execution.VerificationStatus,
				},
			)
			if err != nil {
				return nil, fmt.Errorf("cfel write failed: %w", err)
			}
			execution.CFELID = record.ID

			receipt, err := s.receiptBuilder.BuildFromExecution(execution)
			if err != nil {
				return nil, fmt.Errorf("receipt build failed: %w", err)
			}
			execution.ReceiptID = receipt.ReceiptID

			audit := s.auditLedger.RecordFromExecution(execution, receipt.ReceiptID)
			execution.AuditID = audit.AuditID
			receipt.AuditID = audit.AuditID
		}
	} else {
		request := &executor.ExecuteRequest{
			ProposalID:   prop.ProposalID,
			PlanID:       prop.SourcePlanID,
			Transactions: prop.PaymentCount,
			DryRun:       true,
		}

		var err error
		execution, err = s.executor.ExecuteFromRequest(request)
		if err != nil {
			return nil, fmt.Errorf("dry run failed: %w", err)
		}
	}

	if execution == nil {
		return nil, fmt.Errorf("execution result nil")
	}

	report := s.reportGenerator.GenerateReport(execution)

	return report, nil
}
