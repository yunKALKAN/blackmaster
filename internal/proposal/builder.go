package proposal

import (
	"fmt"
	"time"
)

// ProposalBuilder Proposal oluÃ…Å¸turucu
type ProposalBuilder struct {
	nextProposalID int
}

// NewProposalBuilder yeni bir Proposal oluÃ…Å¸turucu oluÃ…Å¸turur
func NewProposalBuilder() *ProposalBuilder {
	return &ProposalBuilder{
		nextProposalID: 1,
	}
}

// Build Proposal oluÃ…Å¸turur
func (b *ProposalBuilder) Build(proposalID, sourcePlanID, network, treasuryWallet, destination string, amount float64, paymentCount int) (*Proposal, error) {
	proposalID = fmt.Sprintf("PROP-%06d", b.nextProposalID)
	b.nextProposalID++

	proposal := &Proposal{
		ProposalID:     proposalID,
		SourcePlanID:   sourcePlanID,
		CreatedAt:      time.Now(),
		Network:        network,
		TreasuryWallet: treasuryWallet,
		Destination:    destination,
		Amount:         amount,
		PaymentCount:   paymentCount,
		Validation:     "PENDING",
		Ready:          false,
		Version:        "1.0.0",
		Mode:           "PROPOSAL",
	}

	return proposal, nil
}
