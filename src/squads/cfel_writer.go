package squads

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrMissingEvidenceSignature = errors.New("missing evidence signature")
)

type CFELInput struct {
	ProposalID  string
	Signature   string
	TxID        string
	Slot        uint64
	Network     string
	Destination string
	Amount      float64
	Fee         float64
	Status      string
}

type CFELRecord struct {
	ID          string
	ProposalID  string
	Signature   string
	TxID        string
	Slot        uint64
	Network     string
	Destination string
	Amount      float64
	Fee         float64
	Status      string
	CreatedAt   int64
	Locked      bool
}

type CFELWriter struct{}

func NewCFELWriter() *CFELWriter {
	return &CFELWriter{}
}

func (w *CFELWriter) Write(
	input CFELInput,
) (*CFELRecord, error) {

	if input.Signature == "" {
		return nil, ErrMissingEvidenceSignature
	}

	if len(input.Signature) < 8 {
		return nil, fmt.Errorf("invalid evidence signature length: %d", len(input.Signature))
	}

	if input.ProposalID == "" {
		return nil, fmt.Errorf("missing proposal ID")
	}

	if input.Status != "VERIFIED" {
		return nil, fmt.Errorf("cfel evidence cannot lock before VERIFIED status")
	}

	id := "CFEL-" + input.Signature[:8]

	return &CFELRecord{
		ID:          id,
		ProposalID:  input.ProposalID,
		Signature:   input.Signature,
		TxID:        input.TxID,
		Slot:        input.Slot,
		Network:     input.Network,
		Destination: input.Destination,
		Amount:      input.Amount,
		Fee:         input.Fee,
		Status:      input.Status,
		CreatedAt:   time.Now().Unix(),
		Locked:      true,
	}, nil
}
