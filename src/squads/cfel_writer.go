package squads

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrMissingEvidenceSignature = errors.New("missing evidence signature")
)

type CFELRecord struct {
	ID         string
	ProposalID string
	Signature  string
	Status     string
	Slot       uint64
	CreatedAt  int64
	Locked     bool
}

type CFELWriter struct{}

func NewCFELWriter() *CFELWriter {
	return &CFELWriter{}
}

func (w *CFELWriter) Write(
	proposalID string,
	signature string,
	slot uint64,
	status string,
) (*CFELRecord, error) {

	if signature == "" {
		return nil, ErrMissingEvidenceSignature
	}

	if len(signature) < 8 {
		return nil, fmt.Errorf("invalid evidence signature length: %d", len(signature))
	}

	if proposalID == "" {
		return nil, fmt.Errorf("missing proposal ID")
	}

	if status != "FINALIZED" {
		return nil, fmt.Errorf("cfel evidence cannot lock before FINALIZED status")
	}

	id := "CFEL-" + signature[:8]

	return &CFELRecord{
		ID:         id,
		ProposalID: proposalID,
		Signature:  signature,
		Status:     status,
		Slot:       slot,
		CreatedAt:  time.Now().Unix(),
		Locked:     true,
	}, nil
}
