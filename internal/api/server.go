package api

import (
	"fmt"
	"net/http"
	"os"
)

// Server is the MIOS HTTP API and web panel server.
type Server struct {
	handler *Handler
	mux     *http.ServeMux
	addr    string
}

// NewServer creates a new API server.
func NewServer(store Store) *Server {
	svc := NewAPIService(store)
	handler := NewHandler(svc)

	mux := http.NewServeMux()

	// Health & status (unauthenticated)
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/status", RequireAuth(handler.Status))

	// Wallet / treasury
	mux.HandleFunc("/wallet", RequireAuth(handler.Wallet))
	mux.HandleFunc("/treasury", RequireAuth(handler.Treasury))

	// Payments & proposals
	mux.HandleFunc("/payments", RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			handler.errorJSON(w, http.StatusMethodNotAllowed, "only POST")
			return
		}
		handler.CreatePayment(w, r)
	}))
	mux.HandleFunc("/proposals", RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			handler.errorJSON(w, http.StatusMethodNotAllowed, "only POST")
			return
		}
		handler.CreateProposal(w, r)
	}))

	// Transactions
	mux.HandleFunc("/transactions", RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler.ListTransactions(w, r)
			return
		}
		if r.Method == http.MethodPost {
			handler.ExecuteTransaction(w, r)
			return
		}
		handler.errorJSON(w, http.StatusMethodNotAllowed, "only GET or POST")
	}))
	mux.HandleFunc("/transactions/", RequireAuth(handler.GetTransaction))

	// Receipts, audit, CFEL
	mux.HandleFunc("/receipts/", RequireAuth(handler.GetReceipt))
	mux.HandleFunc("/audit/", RequireAuth(handler.GetAudit))
	mux.HandleFunc("/cfel/", RequireAuth(handler.GetCFEL))

	// Static web panel
	webDir := os.Getenv("MIOS_WEB_DIR")
	if webDir == "" {
		webDir = "web"
	}
	if _, err := os.Stat(webDir); err == nil {
		mux.Handle("/", http.FileServer(http.Dir(webDir)))
	}

	return &Server{
		handler: handler,
		mux:     mux,
		addr:    getAddr(),
	}
}

// Run starts the HTTP server.
func (s *Server) Run() error {
	fmt.Printf("MIOS server listening on %s\n", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}

func getAddr() string {
	if p := os.Getenv("MIOS_PORT"); p != "" {
		return ":" + p
	}
	return ":8080"
}
