package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mucize/mios/internal/blockchain"
	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/executor"
)

// HandlerFunc is the API handler.
type Handler struct {
	svc    *APIService
	client *blockchain.Client
}

// NewHandler creates a new API handler.
func NewHandler(svc *APIService) *Handler {
	cfg := &blockchain.Config{
		RPCURL:  config.GetRPCURL(),
		Network: config.GetNetwork(),
		Timeout: 30,
	}
	client, _ := blockchain.NewClient(cfg, nil)
	return &Handler{svc: svc, client: client}
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *Handler) errorJSON(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, map[string]string{"error": msg})
}

// Health returns MIOS health.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"version":   "0.7.0",
		"network":   config.GetNetwork(),
		"timestamp": time.Now().UTC(),
	})
}

// Status returns chain and treasury status.
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	chainStatus, err := h.client.Status(ctx)
	if err != nil {
		h.errorJSON(w, http.StatusServiceUnavailable, fmt.Sprintf("chain status unavailable: %v", err))
		return
	}

	wallet := executor.NewWalletRuntime()
	_ = wallet.Load()

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"network":        config.GetNetwork(),
		"rpc":            config.GetRPCURL(),
		"node_version":   chainStatus.NodeVersion,
		"slot":           chainStatus.Slot,
		"block_height":   chainStatus.BlockHeight,
		"treasury":       wallet.PublicKey,
		"treasury_ready": wallet.Ready,
	})
}

// Wallet returns the connected treasury wallet.
func (h *Handler) Wallet(w http.ResponseWriter, r *http.Request) {
	wallet := executor.NewWalletRuntime()
	_ = wallet.Load()
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"address": wallet.PublicKey,
		"ready":   wallet.Ready,
		"network": config.GetNetwork(),
	})
}

// Treasury returns treasury information.
func (h *Handler) Treasury(w http.ResponseWriter, r *http.Request) {
	h.Wallet(w, r)
}

// CreatePayment creates a payment plan and proposal.
func (h *Handler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var req PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.svc.CreatePaymentRequest(req)
	if err != nil {
		h.errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, resp)
}

// CreateProposal creates a proposal from a payment request.
func (h *Handler) CreateProposal(w http.ResponseWriter, r *http.Request) {
	var req PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.svc.CreatePaymentRequest(req)
	if err != nil {
		h.errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, map[string]string{
		"request_id":  generateRequestID(),
		"proposal_id": resp.ProposalID,
		"plan_id":     resp.PlanID,
		"status":      resp.Status,
	})
}

// ExecuteTransaction executes a real Solana transaction.
func (h *Handler) ExecuteTransaction(w http.ResponseWriter, r *http.Request) {
	var req PaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Accept idempotency key from header or body.
	if req.RequestID == "" {
		req.RequestID = strings.TrimSpace(r.Header.Get("X-Request-ID"))
	}

	resp, err := h.svc.ExecuteTransaction(req)
	if err != nil {
		h.errorJSON(w, http.StatusBadRequest, err.Error())
		return
	}

	h.writeJSON(w, http.StatusCreated, resp)
}

// GetTransaction returns a user request by ID.
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/transactions/")
	if id == "" {
		h.errorJSON(w, http.StatusBadRequest, "transaction id required")
		return
	}

	var ur UserRequest
	if err := h.svc.store.Get(id, &ur); err != nil {
		h.errorJSON(w, http.StatusNotFound, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, ur)
}

// ListTransactions returns recent transactions.
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	records, err := h.svc.store.GetByKind("request")
	if err != nil {
		h.errorJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(records),
		"items": records,
	})
}

// GetReceipt returns a receipt by request ID.
func (h *Handler) GetReceipt(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/receipts/")
	var ur UserRequest
	if err := h.svc.store.Get(id, &ur); err != nil {
		h.errorJSON(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"request_id":   ur.ID,
		"receipt_id":   ur.ReceiptID,
		"signature":    ur.Signature,
		"tx_id":        ur.TxID,
		"slot":         ur.Slot,
		"destination":  ur.Destination,
		"amount":       ur.Amount,
		"explorer_url": ur.ExplorerURL,
	})
}

// GetAudit returns an audit by request ID.
func (h *Handler) GetAudit(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/audit/")
	var ur UserRequest
	if err := h.svc.store.Get(id, &ur); err != nil {
		h.errorJSON(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"request_id": ur.ID,
		"audit_id":   ur.AuditID,
		"signature":  ur.Signature,
		"tx_id":      ur.TxID,
		"slot":       ur.Slot,
	})
}

// GetCFEL returns a CFEL record by request ID.
func (h *Handler) GetCFEL(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/cfel/")
	var ur UserRequest
	if err := h.svc.store.Get(id, &ur); err != nil {
		h.errorJSON(w, http.StatusNotFound, err.Error())
		return
	}
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"request_id": ur.ID,
		"cfel_id":    ur.CFELID,
		"signature":  ur.Signature,
		"tx_id":      ur.TxID,
		"slot":       ur.Slot,
	})
}
