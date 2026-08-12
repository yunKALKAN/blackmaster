package squads

import (
	"testing"
)

func TestProposalApproval(t *testing.T) {

	p := CreateProposal(
		"PROP-001",
		"8JD3xUruQ1WwjCLyBQqRbCtLZNQgX4RFg9EhYwXZKhrB",
		[]byte("MESSAGE_V0"),
		2,
	)

	ApproveProposal(
		p,
		"MEMBER_1",
	)

	if p.Status == "APPROVED" {
		t.Fatal("proposal should not be approved yet")
	}

	ApproveProposal(
		p,
		"MEMBER_2",
	)

	if p.Status != "APPROVED" {
		t.Fatal("proposal approval failed")
	}
}