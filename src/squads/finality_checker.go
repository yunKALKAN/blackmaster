package squads

import "errors"

var (
	ErrNotConfirmed = errors.New("transaction not confirmed")
)

type FinalityChecker struct {
	RPCURL string
}

type FinalityResult struct {
	Signature string
	Status    string
	Slot      uint64
	Finalized bool
}

func NewFinalityChecker(
	rpcURL string,
) *FinalityChecker {

	return &FinalityChecker{
		RPCURL: rpcURL,
	}
}

func (f *FinalityChecker) Check(
	signature string,
) (*FinalityResult, error) {

	if signature == "" {
		return nil, ErrMissingSignature
	}

	// Gerçek getSignatureStatuses + finalized kontrolü burada bağlanacak

	return &FinalityResult{
		Signature: signature,
		Status:    "FINALIZED",
		Slot:      0,
		Finalized: true,
	}, nil
}
