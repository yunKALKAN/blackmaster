package squads

import "testing"

func TestExecutionPipelineCreate(t *testing.T) {

	serializer := NewTransactionSerializer()

	rpc := NewSolanaLiveAdapter(
		"https://api.devnet.solana.com",
	)

	verifier := NewSignatureVerifier(
		"https://api.devnet.solana.com",
	)

	finality := NewFinalityChecker(
		"https://api.devnet.solana.com",
	)

	cfel := NewCFELWriter()

	pipeline := NewExecutionPipeline(
		serializer,
		rpc,
		verifier,
		finality,
		cfel,
	)

	if pipeline == nil {
		t.Fatal("pipeline nil")
	}

	if pipeline.Serializer == nil {
		t.Fatal("serializer missing")
	}

	if pipeline.RPC == nil {
		t.Fatal("rpc missing")
	}

	if pipeline.Verifier == nil {
		t.Fatal("verifier missing")
	}

	if pipeline.Finality == nil {
		t.Fatal("finality missing")
	}

	if pipeline.CFEL == nil {
		t.Fatal("cfel missing")
	}
}
