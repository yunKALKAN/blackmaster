package squads

type SolanaAdapter struct {
	RPC string
}

type TransactionPayload struct {
	FeePayer string

	Blockhash string

	Message *MessageV0

	Status string
}

func NewSolanaAdapter(
	rpc string,
) *SolanaAdapter {

	return &SolanaAdapter{
		RPC: rpc,
	}
}

func PrepareTransaction(
	msg *MessageV0,
) *TransactionPayload {

	if msg == nil {
		return &TransactionPayload{
			Status: "FAILED",
		}
	}

	if !ValidateMessageV0(msg) {
		return &TransactionPayload{
			Status: "INVALID_MESSAGE",
		}
	}

	return &TransactionPayload{
		FeePayer:  msg.FeePayer,
		Blockhash: msg.RecentBlockhash,
		Message:   msg,
		Status:    "READY_FOR_SERIALIZE",
	}
}
