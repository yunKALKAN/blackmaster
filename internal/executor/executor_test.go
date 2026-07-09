package executor

import (
	"testing"
)

func TestExecutor_Execute_DryRun_Success(t *testing.T) {
	// Given
	executor := NewExecutor()
	request := &ExecuteRequest{
		ProposalID:   "PROP-000001",
		PlanID:       "PLAN-000001",
		Transactions: 12,
		DryRun:       true,
	}

	// When
	execution, err := executor.ExecuteFromRequest(request)

	// Then
	if err != nil {
		t.Fatalf("ExecuteFromRequest başarısız: %v", err)
	}

	if execution.Transactions != 12 {
		t.Errorf("Beklenen Transactions: 12, alınan: %d", execution.Transactions)
	}

	if execution.Succeeded != 12 {
		t.Errorf("Beklenen Succeeded: 12, alınan: %d", execution.Succeeded)
	}

	if execution.Failed != 0 {
		t.Errorf("Beklenen Failed: 0, alınan: %d", execution.Failed)
	}

	if execution.Result != "SUCCESS" {
		t.Errorf("Beklenen Result: SUCCESS, alınan: %s", execution.Result)
	}

	if execution.Mode != "SIMULATION" {
		t.Errorf("Beklenen Mode: SIMULATION, alınan: %s", execution.Mode)
	}

	if !execution.DryRun {
		t.Error("DryRun true olmalı")
	}
}

func TestExecutor_Execute_Live_Success(t *testing.T) {
	// Given
	executor := NewExecutor()
	request := &ExecuteRequest{
		ProposalID:   "PROP-000002",
		PlanID:       "PLAN-000002",
		Transactions: 5,
		DryRun:       false,
	}

	// When
	execution, err := executor.ExecuteFromRequest(request)

	// Then
	if err != nil {
		t.Fatalf("ExecuteFromRequest başarısız: %v", err)
	}

	if execution.Transactions != 5 {
		t.Errorf("Beklenen Transactions: 5, alınan: %d", execution.Transactions)
	}

	if execution.Succeeded != 5 {
		t.Errorf("Beklenen Succeeded: 5, alınan: %d", execution.Succeeded)
	}

	if execution.Failed != 0 {
		t.Errorf("Beklenen Failed: 0, alınan: %d", execution.Failed)
	}

	if execution.Result != "SUCCESS" {
		t.Errorf("Beklenen Result: SUCCESS, alınan: %s", execution.Result)
	}

	if execution.Mode != "PROPOSAL" {
		t.Errorf("Beklenen Mode: PROPOSAL, alınan: %s", execution.Mode)
	}

	if execution.DryRun {
		t.Error("DryRun false olmalı")
	}
}