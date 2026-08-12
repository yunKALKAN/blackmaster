package squads

import "errors"

var (
	ErrEmptyTransaction = errors.New("empty transaction bytes")
)

type RPCSender struct {
	RPCURL string
}

type RPCResult struct {
	Signature string
	Status    string
	Slot      uint64
}

func NewRPCSender(url string) *RPCSender {
	return &RPCSender{
		RPCURL: url,
	}
}

func (r *RPCSender) Send(transaction []byte) (*RPCResult, error) {

	if len(transaction) == 0 {
		return nil, ErrEmptyTransaction
	}

	return &RPCResult{
		Signature: "",
		Status:    "READY_FOR_RPC",
		Slot:      0,
	}, nil
}
