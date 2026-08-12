package mzc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClient_Payment_Idempotency(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/mzc/payment" {
			t.Fatalf("expected /api/mzc/payment, got %s", r.URL.Path)
		}
		if r.Header.Get("X-Request-ID") != "PAY-123" {
			t.Fatalf("X-Request-ID not propagated: %s", r.Header.Get("X-Request-ID"))
		}

		var req PaymentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if req.WalletID == "" || req.PanelID == "" || req.AmountMZC == "" || req.To == "" {
			t.Fatalf("missing fields in request: %+v", req)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(PaymentResponse{
			PaymentIntentID: req.PaymentIntentID,
			Status:          "VERIFIED",
			TxHash:          strPtr("0xabc"),
			PanelID:         req.PanelID,
			WalletID:        req.WalletID,
			Asset:           req.Asset,
			ChainID:         req.ChainID,
			To:              req.To,
			AmountMZC:       req.AmountMZC,
			CreatedAt:       time.Now().UTC().Format(time.RFC3339Nano),
			Verification: map[string]interface{}{
				"tx_hash":      "0xabc",
				"block_number": 42,
				"verified":     true,
			},
		})
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := NewClient(server.URL)
	req := PaymentRequest{
		PaymentIntentID: "PAY-123",
		WalletID:        "E81_BALANCE_WALLET",
		PanelID:         "mucizework",
		Asset:           "MZC",
		ChainID:         137,
		To:              "0xe81cbbd77f62509cde88aa6ba1a98cd8c59c13d9",
		AmountMZC:       "1.5",
	}

	resp, err := client.Payment(context.Background(), req)
	if err != nil {
		t.Fatalf("payment: %v", err)
	}
	if resp.Status != "VERIFIED" {
		t.Fatalf("unexpected status: %s", resp.Status)
	}
	if resp.TxHash == nil || *resp.TxHash != "0xabc" {
		t.Fatalf("tx hash not returned: %+v", resp)
	}
	if resp.PaymentIntentID != "PAY-123" {
		t.Fatalf("payment intent id not preserved: %s", resp.PaymentIntentID)
	}
}

func TestClient_Payment_MissingIdempotencyKey(t *testing.T) {
	client := NewClient("http://example.com")
	_, err := client.Payment(context.Background(), PaymentRequest{})
	if err == nil {
		t.Fatalf("expected error for missing PaymentIntentID")
	}
}

func TestClient_Payment_DryRun(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/mzc/payment" {
			t.Fatalf("expected /api/mzc/payment, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("dry_run") != "true" {
			t.Fatalf("expected dry_run=true, got %s", r.URL.Query().Get("dry_run"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(PaymentResponse{
			PaymentIntentID: "PAY-DRY-001",
			Status:          "DRYRUN",
			TxHash:          nil,
			PanelID:         "mucizework",
			WalletID:        "E81_BALANCE_WALLET",
			Asset:           "MZC",
			ChainID:         137,
			To:              "0xe81cbbd77f62509cde88aa6ba1a98cd8c59c13d9",
			AmountMZC:       "0.5",
			CreatedAt:       time.Now().UTC().Format(time.RFC3339Nano),
			Verification: map[string]interface{}{
				"dry_run":     true,
				"transaction": map[string]interface{}{"to": "0x..."},
			},
		})
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := NewClient(server.URL)
	req := PaymentRequest{
		PaymentIntentID: "PAY-DRY-001",
		WalletID:        "E81_BALANCE_WALLET",
		PanelID:         "mucizework",
		Asset:           "MZC",
		ChainID:         137,
		To:              "0xe81cbbd77f62509cde88aa6ba1a98cd8c59c13d9",
		AmountMZC:       "0.5",
		DryRun:          true,
	}

	resp, err := client.Payment(context.Background(), req)
	if err != nil {
		t.Fatalf("payment dry-run: %v", err)
	}
	if resp.Status != "DRYRUN" {
		t.Fatalf("expected DRYRUN, got %s", resp.Status)
	}
	if resp.TxHash != nil {
		t.Fatalf("dry-run must not return a tx_hash: %+v", resp.TxHash)
	}
}

func TestClient_Health(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/mzc/health" {
			t.Fatalf("expected /api/mzc/health, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "ok",
			"chain_id": 137,
		})
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	client := NewClient(server.URL)
	resp, err := client.Health(context.Background())
	if err != nil {
		t.Fatalf("health: %v", err)
	}
	if (*resp)["chain_id"].(float64) != 137 {
		t.Fatalf("unexpected chain_id: %v", (*resp)["chain_id"])
	}
}

func TestClient_NoBaseURL(t *testing.T) {
	client := NewClient("")
	_, err := client.Health(context.Background())
	if err == nil {
		t.Fatalf("expected error for missing base URL")
	}
}

func strPtr(s string) *string { return &s }
