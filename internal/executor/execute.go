package executor

import (
	"fmt"
	"time"

	"github.com/mucize/mios/internal/proposal"
)

// Executor Execution işleyicisi
type Executor struct {
	nextExecutionID int
}

// NewExecutor yeni bir Executor oluşturur
func NewExecutor() *Executor {
	return &Executor{
		nextExecutionID: 1,
	}
}

// Execute Proposal'ı yürütür (native blockchain)
func (e *Executor) Execute(prop *proposal.Proposal, walletRuntime *WalletRuntime, adapter *BlockchainAdapter, broadcast bool) (*Execution, error) {
	executionID := fmt.Sprintf("EXEC-%06d", e.nextExecutionID)
	e.nextExecutionID++

	startedAt := time.Now()

	// Transaction oluştur
	tx, err := adapter.Build(walletRuntime.GetPublicKey(), "TARGET_ADDRESS", 0.001)
	if err != nil {
		return nil, err
	}

	// İmzala
	if err := adapter.Sign(tx); err != nil {
		return nil, err
	}

	// Gönder (broadcast ise)
	if broadcast {
		if err := adapter.Send(tx); err != nil {
			return nil, err
		}
		// Onayla
		if err := adapter.Confirm(tx); err != nil {
			return nil, err
		}
	}

	execution := &Execution{
		ExecutionID:        executionID,
		ProposalID:         prop.ProposalID,
		PlanID:             prop.SourcePlanID,
		StartedAt:          startedAt,
		CompletedAt:        time.Now(),
		DryRun:             !broadcast,
		Transactions:       prop.PaymentCount,
		Succeeded:          prop.PaymentCount,
		Failed:             0,
		Result:             "SUCCESS",
		Mode:             prop.Mode,
		Signature:          tx.Signature,
		TxID:               tx.TxID,
		Slot:               tx.Slot,
		Fee:                tx.Fee,
		ExplorerURL:        tx.ExplorerURL,
		VerificationStatus: tx.VerificationStatus,
	}

	if broadcast {
		execution.Mode = "BROADCAST"
	} else {
		execution.Mode = "SIMULATION"
	}

	return execution, nil
}

// ExecuteFromRequest ExecuteRequest'ten Execution oluşturur
func (e *Executor) ExecuteFromRequest(request *ExecuteRequest) (*Execution, error) {
	executionID := fmt.Sprintf("EXEC-%06d", e.nextExecutionID)
	e.nextExecutionID++

	startedAt := time.Now()

	execution := &Execution{
		ExecutionID:        executionID,
		ProposalID:         request.ProposalID,
		PlanID:             request.PlanID,
		StartedAt:          startedAt,
		CompletedAt:        time.Now(),
		DryRun:             request.DryRun,
		Transactions:       request.Transactions,
		Succeeded:          request.Transactions,
		Failed:             0,
		Result:             "SUCCESS",
		Mode:               "PROPOSAL",
		Signature:          "", // ExecuteFromRequest'de boş
		TxID:               "", // ExecuteFromRequest'de boş
		Slot:               0,  // ExecuteFromRequest'de 0
		Fee:                0,
		ExplorerURL:        "",
		VerificationStatus: "PENDING",
	}

	if request.DryRun {
		execution.Mode = "SIMULATION"
	}

	return execution, nil
}