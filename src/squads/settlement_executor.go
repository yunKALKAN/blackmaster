package squads

import "fmt"

type SettlementExecutor struct {
	Pipeline *ExecutionPipeline
}

type SettlementResult struct {
	Signature string
	Status    string
	CFELID    string
}

func NewSettlementExecutor(
	pipeline *ExecutionPipeline,
) *SettlementExecutor {

	return &SettlementExecutor{
		Pipeline: pipeline,
	}
}

func (s *SettlementExecutor) ExecuteSettlement(
	message []byte,
) (*SettlementResult, error) {

	if s == nil {
		return nil, fmt.Errorf("settlement executor is nil")
	}

	if s.Pipeline == nil {
		return nil, fmt.Errorf("execution pipeline is nil")
	}

	if len(message) == 0 {
		return nil, fmt.Errorf("empty settlement message")
	}

	result, err := s.Pipeline.Execute(message)

	if err != nil {
		return nil, fmt.Errorf(
			"pipeline execution failed: %w",
			err,
		)
	}

	if result == nil {
		return nil, fmt.Errorf(
			"pipeline returned nil result",
		)
	}

	fmt.Println("===== SETTLEMENT RESULT =====")
	fmt.Println("SIGNATURE:", result.Signature)
	fmt.Println("STATUS   :", result.Status)
	fmt.Println("CFEL ID  :", result.CFELID)

	if result.Signature == "" {
		return nil, fmt.Errorf(
			"missing settlement signature",
		)
	}

	if result.Status != "FINALIZED" {
		return nil, fmt.Errorf(
			"settlement not finalized: %s",
			result.Status,
		)
	}

	if result.CFELID == "" {
		return nil, fmt.Errorf(
			"missing CFEL evidence ID",
		)
	}

	return &SettlementResult{

		Signature: result.Signature,

		Status: result.Status,

		CFELID: result.CFELID,
	}, nil
}
