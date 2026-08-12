package policy

import (
	"testing"
)

func TestEngine_Evaluate_Success(t *testing.T) {
	// Given
	engine := NewEngine()
	request := &TransferRequest{
		Amount:     100,
		Asset:      "ETH",
		FromWallet: "wallet-001",
		ToWallet:   "wallet-002",
		Actor:      "admin",
		Timestamp:  "2026-07-08T08:30:00Z",
	}

	// When
	overall := engine.EvaluateOverall(request)

	// Then
	if overall != "PASS" {
		t.Errorf("Beklenen: PASS, Alınan: %s", overall)
	}
}

func TestEngine_Evaluate_MultiSigFail(t *testing.T) {
	// Given
	engine := NewEngine()
	request := &TransferRequest{
		Amount:     1500, // 1000 üzeri
		Asset:      "ETH",
		FromWallet: "wallet-001",
		ToWallet:   "wallet-002",
		Actor:      "admin",
		Timestamp:  "2026-07-08T08:30:00Z",
	}

	// When
	overall := engine.EvaluateOverall(request)

	// Then
	if overall != "FAIL" {
		t.Errorf("Beklenen: FAIL, Alınan: %s", overall)
	}
}

func TestEngine_Evaluate_MaxTransferFail(t *testing.T) {
	// Given
	engine := NewEngine()
	request := &TransferRequest{
		Amount:     6000, // 5000 üzeri
		Asset:      "ETH",
		FromWallet: "wallet-001",
		ToWallet:   "wallet-002",
		Actor:      "admin",
		Timestamp:  "2026-07-08T08:30:00Z",
	}

	// When
	overall := engine.EvaluateOverall(request)

	// Then
	if overall != "FAIL" {
		t.Errorf("Bekenen: FAIL, Alınan: %s", overall)
	}
}

func TestEngine_Evaluate_TreasuryReserveFail(t *testing.T) {
	// Given
	engine := NewEngine()
	request := &TransferRequest{
		Amount:     9001, // 10000 - 9001 = 999 < 1000 rezerv
		Asset:      "ETH",
		FromWallet: "wallet-001",
		ToWallet:   "wallet-002",
		Actor:      "admin",
		Timestamp:  "2026-07-08T08:30:00Z",
	}

	// When
	overall := engine.EvaluateOverall(request)

	// Then
	if overall != "FAIL" {
		t.Errorf("Beklenen: FAIL, Alınan: %s", overall)
	}
}

func TestMultiSigPolicy_Evaluate_Pass(t *testing.T) {
	// Given
	policy := &MultiSigPolicy{}
	request := &TransferRequest{
		Amount: 500,
	}

	// When
	result := policy.Evaluate(request)

	// Then
	if result.Status != "PASS" {
		t.Errorf("Bekenen: PASS, Alınan: %s", result.Status)
	}
}

func TestMultiSigPolicy_Evaluate_Fail(t *testing.T) {
	// Given
	policy := &MultiSigPolicy{}
	request := &TransferRequest{
		Amount: 1500,
	}

	// When
	result := policy.Evaluate(request)

	// Then
	if result.Status != "FAIL" {
		t.Errorf("Bekenen: FAIL, Alınan: %s", result.Status)
	}
}

func TestDailyLimitPolicy_Evaluate_Pass(t *testing.T) {
	// Given
	policy := NewDailyLimitPolicy(10000)
	request := &TransferRequest{
		Amount: 5000,
	}

	// When
	result := policy.Evaluate(request)

	// Then
	if result.Status != "PASS" {
		t.Errorf("Bekenen: PASS, Alınan: %s", result.Status)
	}
}

func TestDailyLimitPolicy_Evaluate_Fail(t *testing.T) {
	// Given
	policy := NewDailyLimitPolicy(10000)
	policy.dailyUsed = 5000 // Günlük kullanımı ayarla
	request := &TransferRequest{
		Amount: 6000, // 5000 + 6000 = 11000 > 10000
	}

	// When
	result := policy.Evaluate(request)

	// Then
	if result.Status != "FAIL" {
		t.Errorf("Bekenen: FAIL, Alınan: %s", result.Status)
	}
}
