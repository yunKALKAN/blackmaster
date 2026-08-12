package squads

type SignRequest struct {
	Transaction *CompiledTransaction

	Signer string
}

type SignedTransaction struct {
	Payload *CompiledTransaction

	Signer string

	Signature string

	Status string
}

func SignTransaction(
	req SignRequest,
) *SignedTransaction {

	if req.Transaction == nil {

		return &SignedTransaction{
			Status: "FAILED",
		}
	}

	if req.Signer == "" {

		return &SignedTransaction{
			Status: "MISSING_SIGNER",
		}
	}

	return &SignedTransaction{
		Payload:   req.Transaction,
		Signer:    req.Signer,
		Signature: "PENDING_SIGNATURE",
		Status:    "SIGNED_READY",
	}
}
