package proposal

import (
	"fmt"
	"time"
)

// ProposalBuilder Proposal oluşturucu
type ProposalBuilder struct {
	nextProposalID int
}

// NewProposalBuilder yeni bir Proposal oluşturucu oluşturur
func NewProposalBuilder() *ProposalBuilder {
	return &ProposalBuilder{
		nextProposalID: 1,
	}
}

// Build Proposal oluşturur
func (b *ProposalBuilder) Build(proposalID, sourcePlanID, network, treasuryWallet string, paymentCount int) (*Proposal, error) {
	proposalID = fmt.Sprintf("PROP-%06d", b.nextProposalID)
	b.nextProposalID++

	proposal := &Proposal{
		ProposalID:     proposalID,
		SourcePlanID:   sourcePlanID,
		CreatedAt:      time.Now(),
		Network:        network,
		TreasuryWallet: treasuryWallet,
		PaymentCount:   paymentCount,
		Validation:     "PENDING",
		Ready:          false,
		Version:        "1.0.0",
		Mode:           "PROPOSAL",
	}

	return proposal, nil
}