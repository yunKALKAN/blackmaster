package squads

import "time"

type Proposal struct {
	ID string

	Vault string

	TransactionMessage []byte

	Threshold uint16

	Approvals []string

	Status string

	CreatedAt int64
}

func CreateProposal(
	id string,
	vault string,
	message []byte,
	threshold uint16,
) *Proposal {

	return &Proposal{
		ID:                 id,
		Vault:              vault,
		TransactionMessage: message,
		Threshold:          threshold,
		Approvals:          []string{},
		Status:             "PENDING_APPROVAL",
		CreatedAt:          time.Now().Unix(),
	}
}

func ApproveProposal(
	p *Proposal,
	member string,
) {

	if p == nil {
		return
	}

	p.Approvals = append(
		p.Approvals,
		member,
	)

	if uint16(len(p.Approvals)) >= p.Threshold {
		p.Status = "APPROVED"
	}
}
