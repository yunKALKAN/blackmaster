package executor

import (
	"fmt"

	"github.com/mucize/mios/internal/proposal"
)

type Executor struct {
	adapter *BlockchainAdapter
}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) ExecuteFromRequest(
	request *ExecuteRequest,
) (*Execution, error) {

	if request == nil {
		return nil, fmt.Errorf("execute request nil")
	}

	if !request.DryRun {
		return nil, fmt.Errorf("live execution requires Execute(); ExecuteFromRequest only supports dry-run")
	}

	return &Execution{
		ProposalID:         request.ProposalID,
		PlanID:             request.PlanID,
		Transactions:       request.Transactions,
		Succeeded:          request.Transactions,
		Failed:             0,
		Result:             "SUCCESS",
		Mode:               "SIMULATION",
		DryRun:             true,
		VerificationStatus: "SIMULATED",
	}, nil
}

func (e *Executor) Execute(
	prop *proposal.Proposal,
	wallet *WalletRuntime,
	adapter *BlockchainAdapter,
	broadcast bool,
) (*Execution, error) {

	if prop == nil {
		return nil, fmt.Errorf("proposal nil")
	}

	if wallet == nil {
		return nil, fmt.Errorf("wallet nil")
	}

	if !broadcast {
		return &Execution{
			ProposalID:         prop.ProposalID,
			PlanID:             prop.SourcePlanID,
			Transactions:       prop.PaymentCount,
			Succeeded:          prop.PaymentCount,
			Failed:             0,
			Result:             "SUCCESS",
			Mode:               "SIMULATION",
			DryRun:             true,
			VerificationStatus: "SIMULATED",
		}, nil
	}

	if adapter == nil {
		return nil, fmt.Errorf("broadcast requires a blockchain adapter")
	}

	if prop.Destination == "" {
		return nil, fmt.Errorf("proposal destination missing")
	}

	if prop.Amount <= 0 {
		return nil, fmt.Errorf("proposal amount must be greater than zero")
	}

	if !wallet.Ready {
		return nil, fmt.Errorf("wallet not ready")
	}

	tx, err := adapter.ExecuteTransfer(
		wallet.PublicKey,
		prop.Destination,
		prop.Amount,
	)
	if err != nil {
		return nil, fmt.Errorf("execute transfer: %w", err)
	}

	return &Execution{
		ProposalID:         prop.ProposalID,
		PlanID:             prop.SourcePlanID,
		Result:             "SUCCESS",
		Mode:               "BROADCAST",
		Signature:          tx.Signature,
		TxID:               tx.TxID,
		Slot:               tx.Slot,
		Fee:                tx.Fee,
		ExplorerURL:        tx.ExplorerURL,
		Transactions:       prop.PaymentCount,
		Succeeded:          prop.PaymentCount,
		Failed:             0,
		DryRun:             false,
		VerificationStatus: tx.VerificationStatus,
	}, nil
}
