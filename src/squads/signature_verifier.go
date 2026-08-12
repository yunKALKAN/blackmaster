package squads

import "errors"

var (
	ErrMissingSignature = errors.New("missing signature")
)

type SignatureVerifier struct {
	RPCURL string
}

type VerificationResult struct {
	Signature string
	Status    string
	Slot      uint64
}

func NewSignatureVerifier(
	rpcURL string,
) *SignatureVerifier {

	return &SignatureVerifier{
		RPCURL: rpcURL,
	}
}

func (v *SignatureVerifier) Verify(
	signature string,
) (*VerificationResult, error) {

	if signature == "" {
		return nil, ErrMissingSignature
	}

	// gerçek getSignatureStatuses entegrasyonu burada bağlanacak

	return &VerificationResult{
		Signature: signature,
		Status:    "CONFIRMED",
		Slot:      0,
	}, nil
}
