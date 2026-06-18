package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/bashiri/prediction-market/pkg/middleware"
)

type account struct {
	Available int64
	Held      int64
}

type holdRecord struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	MarketID  uuid.UUID
	Amount    int64
	CreatedAt time.Time
}

type ledgerEntry struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Type      string    `json:"type"`
	Amount    int64     `json:"amount"`
	Balance   int64     `json:"balance"`
	Reference string    `json:"reference,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type WalletService struct {
	mu       sync.RWMutex
	accounts map[uuid.UUID]*account
	holds    map[uuid.UUID]*holdRecord
	ledger   []ledgerEntry
}

func main() {
	ws := &WalletService{
		accounts: make(map[uuid.UUID]*account),
		holds:    make(map[uuid.UUID]*holdRecord),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/wallet/{userID}/balance", ws.handleGetBalance)
	mux.HandleFunc("POST /api/v1/wallet/{userID}/deposit", ws.handleDeposit)
	mux.HandleFunc("POST /api/v1/wallet/{userID}/hold", ws.handleHold)
	mux.HandleFunc("POST /api/v1/wallet/{userID}/release/{holdID}", ws.handleRelease)
	mux.HandleFunc("POST /api/v1/wallet/{userID}/settle", ws.handleSettle)
	mux.HandleFunc("GET /api/v1/wallet/{userID}/ledger", ws.handleLedger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	handler := middleware.CORS(middleware.Logger(mux))
	log.Printf("wallet-service listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func (ws *WalletService) getOrCreate(userID uuid.UUID) *account {
	if a, ok := ws.accounts[userID]; ok {
		return a
	}
	a := &account{Available: 0, Held: 0}
	ws.accounts[userID] = a
	return a
}

func (ws *WalletService) logLedger(userID uuid.UUID, typ string, amount, balance int64, ref string) {
	ws.ledger = append(ws.ledger, ledgerEntry{
		ID:        uuid.New(),
		UserID:    userID,
		Type:      typ,
		Amount:    amount,
		Balance:   balance,
		Reference: ref,
		CreatedAt: time.Now(),
	})
}

func (ws *WalletService) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		http.Error(w, `{"error":"invalid user"}`, http.StatusBadRequest)
		return
	}

	ws.mu.RLock()
	acct := ws.getOrCreate(userID)
	bal := struct {
		UserID         string `json:"user_id"`
		AvailableCents int64  `json:"available_cents"`
		HeldCents      int64  `json:"held_cents"`
		TotalCents     int64  `json:"total_cents"`
	}{
		UserID:         userID.String(),
		AvailableCents: acct.Available,
		HeldCents:      acct.Held,
		TotalCents:     acct.Available + acct.Held,
	}
	ws.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bal)
}

func (ws *WalletService) handleDeposit(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		http.Error(w, `{"error":"invalid user"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		AmountCents int64 `json:"amount_cents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountCents <= 0 {
		http.Error(w, `{"error":"invalid amount"}`, http.StatusBadRequest)
		return
	}

	ws.mu.Lock()
	acct := ws.getOrCreate(userID)
	acct.Available += req.AmountCents
	bal := acct.Available
	ws.logLedger(userID, "deposit", req.AmountCents, bal, "")
	ws.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "completed",
		"amount_cents":    req.AmountCents,
		"available_cents": bal,
	})
}

func (ws *WalletService) handleHold(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		http.Error(w, `{"error":"invalid user"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		MarketID   string `json:"market_id"`
		AmountCents int64 `json:"amount_cents"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountCents <= 0 {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	marketID, err := uuid.Parse(req.MarketID)
	if err != nil {
		http.Error(w, `{"error":"invalid market"}`, http.StatusBadRequest)
		return
	}

	ws.mu.Lock()
	acct := ws.getOrCreate(userID)
	if acct.Available < req.AmountCents {
		ws.mu.Unlock()
		http.Error(w, `{"error":"insufficient balance"}`, http.StatusBadRequest)
		return
	}

	acct.Available -= req.AmountCents
	acct.Held += req.AmountCents

	holdID := uuid.New()
	ws.holds[holdID] = &holdRecord{
		ID:        holdID,
		UserID:    userID,
		MarketID:  marketID,
		Amount:    req.AmountCents,
		CreatedAt: time.Now(),
	}
	ws.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"hold_id":         holdID.String(),
		"amount_cents":    req.AmountCents,
		"available_cents": acct.Available,
	})
}

func (ws *WalletService) handleRelease(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		http.Error(w, `{"error":"invalid user"}`, http.StatusBadRequest)
		return
	}

	holdID, err := uuid.Parse(r.PathValue("holdID"))
	if err != nil {
		http.Error(w, `{"error":"invalid hold"}`, http.StatusBadRequest)
		return
	}

	ws.mu.Lock()
	hold, ok := ws.holds[holdID]
	if !ok {
		ws.mu.Unlock()
		http.Error(w, `{"error":"hold not found"}`, http.StatusNotFound)
		return
	}
	if hold.UserID != userID {
		ws.mu.Unlock()
		http.Error(w, `{"error":"hold belongs to another user"}`, http.StatusForbidden)
		return
	}

	acct := ws.getOrCreate(userID)
	acct.Held -= hold.Amount
	acct.Available += hold.Amount
	delete(ws.holds, holdID)
	ws.logLedger(userID, "hold_release", hold.Amount, acct.Available, holdID.String())
	ws.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":          "released",
		"amount_cents":    hold.Amount,
		"available_cents": acct.Available,
	})
}

type settleRequest struct {
	FromUserID   string `json:"from_user_id"`
	ToUserID     string `json:"to_user_id"`
	AmountCents  int64  `json:"amount_cents"`
	Reference    string `json:"reference"`
}

func (ws *WalletService) handleSettle(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		http.Error(w, `{"error":"invalid user"}`, http.StatusBadRequest)
		return
	}

	var req settleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	fromID, err := uuid.Parse(req.FromUserID)
	if err != nil {
		http.Error(w, `{"error":"invalid from_user"}`, http.StatusBadRequest)
		return
	}
	toID, err := uuid.Parse(req.ToUserID)
	if err != nil {
		http.Error(w, `{"error":"invalid to_user"}`, http.StatusBadRequest)
		return
	}

	if fromID != userID {
		http.Error(w, `{"error":"can only settle from own account"}`, http.StatusForbidden)
		return
	}

	ws.mu.Lock()
	fromAcct := ws.getOrCreate(fromID)
	toAcct := ws.getOrCreate(toID)

	if fromAcct.Available < req.AmountCents {
		ws.mu.Unlock()
		http.Error(w, `{"error":"insufficient available funds"}`, http.StatusBadRequest)
		return
	}

	fromAcct.Available -= req.AmountCents
	toAcct.Available += req.AmountCents

	ws.logLedger(fromID, "trade_settle", -req.AmountCents, fromAcct.Available, req.Reference)
	ws.logLedger(toID, "trade_settle", req.AmountCents, toAcct.Available, req.Reference)
	ws.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "settled"})
}

func (ws *WalletService) handleLedger(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userID"))
	if err != nil {
		http.Error(w, `{"error":"invalid user"}`, http.StatusBadRequest)
		return
	}

	ws.mu.RLock()
	var entries []ledgerEntry
	for _, e := range ws.ledger {
		if e.UserID == userID {
			entries = append(entries, e)
		}
	}
	ws.mu.RUnlock()

	if entries == nil {
		entries = []ledgerEntry{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entries)
}
