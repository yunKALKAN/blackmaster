package squads

import "fmt"

type ExecutionPipeline struct {
	Serializer *TransactionSerializer
	RPC        *SolanaLiveAdapter
	Verifier   *SignatureVerifier
	Finality   *FinalityChecker
	CFEL       *CFELWriter
}

type PipelineResult struct {
	Signature string
	Status    string
	CFELID    string
}

func NewExecutionPipeline(
	serializer *TransactionSerializer,
	rpc *SolanaLiveAdapter,
	verifier *SignatureVerifier,
	finality *FinalityChecker,
	cfel *CFELWriter,
) *ExecutionPipeline {

	return &ExecutionPipeline{
		Serializer: serializer,
		RPC:        rpc,
		Verifier:   verifier,
		Finality:   finality,
		CFEL:       cfel,
	}
}

func (p *ExecutionPipeline) Execute(
	message []byte,
) (*PipelineResult, error) {

	// ============================
	// DEPENDENCY CHECK
	// ============================

	if p.Serializer == nil {
		return nil, fmt.Errorf(
			"missing transaction serializer",
		)
	}

	if p.RPC == nil {
		return nil, fmt.Errorf(
			"missing solana rpc adapter",
		)
	}

	if p.Verifier == nil {
		return nil, fmt.Errorf(
			"missing signature verifier",
		)
	}

	if p.Finality == nil {
		return nil, fmt.Errorf(
			"missing finality checker",
		)
	}

	if p.CFEL == nil {
		return nil, fmt.Errorf(
			"missing cfel writer",
		)
	}

	// ============================
	// SERIALIZE
	// ============================

	tx, err := p.Serializer.Serialize(
		message,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"serialize failed: %w",
			err,
		)
	}

	// ============================
	// BROADCAST
	// ============================

	rpcResult, err := p.RPC.SendRawTransaction(
		tx.Encoded,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"broadcast failed: %w",
			err,
		)
	}

	signature := rpcResult.Result

	if signature == "" {
		return nil, fmt.Errorf(
			"empty signature returned",
		)
	}

	// ============================
	// SIGNATURE VERIFY
	// ============================

	verifyResult, err := p.Verifier.Verify(
		signature,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"signature verification failed: %w",
			err,
		)
	}

	// ============================
	// FINALITY CHECK
	// ============================

	finality, err := p.Finality.Check(
		signature,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"finality failed: %w",
			err,
		)
	}

	if !finality.Finalized {

		return nil, fmt.Errorf(
			"transaction not finalized",
		)
	}

	// ============================
	// CFEL EVIDENCE WRITE
	// ============================

	record, err := p.CFEL.Write(
		CFELInput{
			ProposalID: "MIOS-PROPOSAL",
			Signature:  signature,
			Slot:       finality.Slot,
			Status:     finality.Status,
		},
	)

	if err != nil {

		return nil, fmt.Errorf(
			"cfel write failed: %w",
			err,
		)
	}

	if record == nil {

		return nil, fmt.Errorf(
			"cfel returned nil record",
		)
	}

	if record.ID == "" {

		return nil, fmt.Errorf(
			"empty cfel id",
		)
	}

	if record.Signature != signature {

		return nil, fmt.Errorf(
			"cfel signature mismatch",
		)
	}

	if !record.Locked {

		return nil, fmt.Errorf(
			"cfel evidence not locked",
		)
	}

	// ============================
	// SUCCESS
	// ============================

	return &PipelineResult{

		Signature: verifyResult.Signature,

		Status: finality.Status,

		CFELID: record.ID,
	}, nil
}
