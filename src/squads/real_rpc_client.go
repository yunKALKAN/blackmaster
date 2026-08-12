package squads

import (
	"errors"
)

var (
	ErrMissingRPCURL = errors.New("missing rpc url")
)

type RealRPCClient struct {
	URL string
}

type RPCSubmission struct {
	Signature string
	Status    string
}

func NewRealRPCClient(url string) (*RealRPCClient, error) {

	if url == "" {
		return nil, ErrMissingRPCURL
	}

	return &RealRPCClient{
		URL: url,
	}, nil
}

func (c *RealRPCClient) Submit(
	transaction []byte,
) (*RPCSubmission, error) {

	if len(transaction) == 0 {
		return nil, ErrEmptyTransaction
	}

	// gerçek sendTransaction entegrasyonu burada bağlanacak

	return &RPCSubmission{
		Signature: "",
		Status:    "SUBMITTED",
	}, nil
}
