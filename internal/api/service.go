package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/executor"
	"github.com/mucize/mios/internal/payment"
	"github.com/mucize/mios/internal/proposal"
)

// APIService orchestrates payment build, proposal and execution for the web API.
type APIService struct {
	paymentBuilder    *payment.Builder
	proposalBuilder   *proposal.ProposalBuilder
	proposalValidator *proposal.Validator
	executeService    *payment.ExecuteService
	policy            *PolicyAuthorizer
	store             Store
}

// NewAPIService creates a new API service with the given store.
func NewAPIService(store Store) *APIService {
	return &APIService{
		paymentBuilder:    payment.NewBuilder(),
		proposalBuilder:   proposal.NewProposalBuilder(),
		proposalValidator: proposal.NewValidator(),
		executeService:    payment.NewExecuteService(),
		policy:            NewPolicyAuthorizer(),
		store:             store,
	}
}

// CreatePaymentRequest creates a payment plan and proposal from a user request.
func (s *APIService) CreatePaymentRequest(req PaymentRequest) (*PaymentResponse, error) {
	if err := config.ValidateNetwork(); err != nil {
		return nil, err
	}
	if req.Destination == "" {
		return nil, fmt.Errorf("destination is required")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}

	wallet := executor.NewWalletRuntime()
	_ = wallet.Load()

	plan, err := s.paymentBuilder.BuildWith(req.Destination, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("build payment plan: %w", err)
	}

	prop, err := s.proposalBuilder.Build(
		"",
		plan.PlanID,
		config.GetNetwork(),
		wallet.PublicKey,
		req.Destination,
		req.Amount,
		plan.PaymentCount,
	)
	if err != nil {
		return nil, fmt.Errorf("build proposal: %w", err)
	}

	if err := s.proposalValidator.Validate(prop); err != nil {
		return nil, fmt.Errorf("validate proposal: %w", err)
	}

	return &PaymentResponse{
		PaymentID:   "PAY-001",
		PlanID:      plan.PlanID,
		ProposalID:  prop.ProposalID,
		Destination: prop.Destination,
		Amount:      fmt.Sprintf("%.9f SOL", prop.Amount),
		Network:     prop.Network,
		Status:      "PROPOSED",
	}, nil
}

// ExecuteTransaction builds, proposes and executes a real Solana transaction.
func (s *APIService) ExecuteTransaction(req PaymentRequest) (*TransactionResponse, error) {
	if err := config.ValidateNetwork(); err != nil {
		return nil, err
	}
	if err := s.policy.Authorize(req); err != nil {
		return nil, err
	}

	requestID := strings.TrimSpace(req.RequestID)
	if requestID == "" {
		requestID = generateRequestID()
	} else {
		var existing UserRequest
		if err := s.store.Get(requestID, &existing); err == nil {
			if existing.Destination != req.Destination || existing.Amount != req.Amount {
				return nil, fmt.Errorf("idempotency conflict: request %s exists with different destination or amount", requestID)
			}
			return s.responseFromUserRequest(&existing), nil
		}
	}

	wallet := executor.NewWalletRuntime()
	_ = wallet.Load()

	plan, err := s.paymentBuilder.BuildWith(req.Destination, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("build payment plan: %w", err)
	}

	prop, err := s.proposalBuilder.Build(
		"",
		plan.PlanID,
		config.GetNetwork(),
		wallet.PublicKey,
		req.Destination,
		req.Amount,
		plan.PaymentCount,
	)
	if err != nil {
		return nil, fmt.Errorf("build proposal: %w", err)
	}

	if err := s.proposalValidator.Validate(prop); err != nil {
		return nil, fmt.Errorf("validate proposal: %w", err)
	}

	report, err := s.executeService.Execute(prop, true)
	if err != nil {
		return nil, fmt.Errorf("execute: %w", err)
	}

	now := time.Now()
	ur := UserRequest{
		ID:           requestID,
		Destination:  req.Destination,
		Amount:       req.Amount,
		Network:      config.GetNetwork(),
		Status:       report.Result,
		PaymentID:    "PAY-001",
		PlanID:       plan.PlanID,
		ProposalID:   prop.ProposalID,
		Signature:    report.Signature,
		TxID:         report.TxID,
		Slot:         int64(report.Slot),
		Source:       report.Source,
		Fee:          report.Fee,
		Confirmation: report.Confirmation,
		MetaErr:      report.MetaErr,
		CFELID:       report.CFELID,
		ReceiptID:    report.ReceiptID,
		AuditID:      report.AuditID,
		ExplorerURL:  report.ExplorerURL,
		CreatedAt:    now,
		CompletedAt:  now,
	}

	if err := s.store.Save(ur.ID, "request", ur, map[string]string{
		"signature": ur.Signature,
		"proposal":  ur.ProposalID,
	}); err != nil {
		return nil, fmt.Errorf("save request: %w", err)
	}

	return s.responseFromUserRequest(&ur), nil
}

func (s *APIService) responseFromUserRequest(ur *UserRequest) *TransactionResponse {
	return &TransactionResponse{
		RequestID:    ur.ID,
		Signature:    ur.Signature,
		TxID:         ur.TxID,
		Slot:         ur.Slot,
		Confirmation: ur.Confirmation,
		MetaErr:      ur.MetaErr,
		Source:       ur.Source,
		Network:      ur.Network,
		Destination:  ur.Destination,
		Amount:       fmt.Sprintf("%.9f SOL", ur.Amount),
		Fee:          fmt.Sprintf("%.9f SOL", ur.Fee),
		Status:       ur.Status,
		CFELID:       ur.CFELID,
		ReceiptID:    ur.ReceiptID,
		AuditID:      ur.AuditID,
		ExplorerURL:  ur.ExplorerURL,
	}
}

func generateRequestID() string {
	return fmt.Sprintf("REQ-%d", time.Now().UnixNano())
}
