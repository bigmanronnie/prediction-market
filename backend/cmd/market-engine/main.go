package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/bashiri/prediction-market/internal/amm"
	"github.com/bashiri/prediction-market/internal/matching"
	"github.com/bashiri/prediction-market/internal/models"
	"github.com/bashiri/prediction-market/internal/wallet"
	"github.com/bashiri/prediction-market/pkg/middleware"
	"github.com/bashiri/prediction-market/pkg/types"
)

type UserPosition struct {
	YesContracts int64
	NoContracts  int64
	TotalBought  int64
	TotalSold    int64
}

type orderHold struct {
	HoldID uuid.UUID
	UserID uuid.UUID
}

type priceSnapshot struct {
	YesPrice  int       `json:"yes_price"`
	NoPrice   int       `json:"no_price"`
	Timestamp time.Time `json:"timestamp"`
}

type MarketEngine struct {
	engine        *matching.Engine
	pools         map[uuid.UUID]*amm.AMMPool
	markets       map[uuid.UUID]*models.Market
	orders        map[uuid.UUID]*models.Order
	orderHolds    map[uuid.UUID][]orderHold
	trades        []*models.Trade
	mu            sync.RWMutex
	wallet        *wallet.Client
	userPositions map[uuid.UUID]map[uuid.UUID]*UserPosition
	marketVolumes map[uuid.UUID]int64
	priceHistory  map[uuid.UUID][]priceSnapshot
	clients       map[*websocket.Conn]bool
	broadcast     chan []byte
	upgrader      websocket.Upgrader
}

func main() {
	walletURL := os.Getenv("WALLET_SERVICE_URL")
	if walletURL == "" {
		walletURL = "http://localhost:8083"
	}

	me := &MarketEngine{
		engine:        matching.NewEngine(),
		pools:         make(map[uuid.UUID]*amm.AMMPool),
		markets:       make(map[uuid.UUID]*models.Market),
		orders:        make(map[uuid.UUID]*models.Order),
		orderHolds:    make(map[uuid.UUID][]orderHold),
		wallet:        wallet.NewClient(walletURL),
		userPositions: make(map[uuid.UUID]map[uuid.UUID]*UserPosition),
		marketVolumes: make(map[uuid.UUID]int64),
		priceHistory:  make(map[uuid.UUID][]priceSnapshot),
		clients:       make(map[*websocket.Conn]bool),
		broadcast:     make(chan []byte, 256),
		upgrader:      websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
	}

	go me.handleBroadcasts()

	seedMarkets(me)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/markets", me.handleListMarkets)
	mux.HandleFunc("GET /api/v1/markets/{id}", me.handleGetMarket)
	mux.HandleFunc("POST /api/v1/markets", me.handleCreateMarket)
	mux.HandleFunc("POST /api/v1/orders", me.handlePlaceOrder)
	mux.HandleFunc("POST /api/v1/orders/{id}/cancel", me.handleCancelOrder)
	mux.HandleFunc("GET /api/v1/orders/{id}", me.handleGetOrder)
	mux.HandleFunc("GET /api/v1/markets/{id}/orderbook", me.handleOrderBook)
	mux.HandleFunc("GET /api/v1/markets/{id}/trades", me.handleGetTrades)
	mux.HandleFunc("GET /api/v1/users/{id}/positions", me.handleGetPositions)
	mux.HandleFunc("GET /api/v1/markets/{id}/price-history", me.handlePriceHistory)
	mux.HandleFunc("GET /api/v1/users/{id}/orders", me.handleUserOrders)
	mux.HandleFunc("POST /api/v1/admin/markets/{id}/resolve", me.handleResolveMarket)
	mux.HandleFunc("GET /ws", me.handleWebSocket)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	handler := middleware.CORS(middleware.Logger(mux))
	log.Printf("market-engine listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func seedMarkets(me *MarketEngine) {
	markets := []struct {
		id       string
		question string
		category string
	}{
		{"a1b2c3d4-e5f6-7890-abcd-ef1234567890", "Will Kenya GDP grow 5%+ in 2026?", "economics"},
		{"b2c3d4e5-f6a7-8901-bcde-f12345678901", "Will Gor Mahia win the next league match?", "sports"},
		{"c3d4e5f6-a7b8-9012-cdef-123456789012", "Will inflation drop below 5% this quarter?", "economics"},
		{"d4e5f6a7-b8c9-0123-defa-123456789013", "Will Kenya qualify for AFCON 2027?", "sports"},
		{"e5f6a7b8-c9d0-1234-efab-123456789014", "Will the Kenyan Shilling strengthen to 140 against USD by Dec 2026?", "economics"},
		{"f6a7b8c9-d0e1-2345-fabc-123456789015", "Will Raila Odinga win AUC Chairmanship in 2026?", "politics"},
		{"a7b8c9d0-e1f2-3456-abcd-123456789016", "Will Nairobi experience >50mm rainfall in March 2026?", "weather"},
		{"b8c9d0e1-f2a3-4567-bcde-123456789017", "Will Safaricom's M-Pesa revenue exceed 150B KSH in FY2026?", "economics"},
		{"c9d0e1f2-a3b4-5678-cdef-123456789018", "Will Kenya host the Africities Summit in 2027?", "politics"},
		{"d0e1f2a3-b4c5-6789-defa-123456789019", "Will a Kenyan athlete win gold at 2026 Commonwealth Games?", "sports"},
		{"e1f2a3b4-c5d6-7890-efab-12345678901a", "Will Kenya's inflation rate stay below 6% in H2 2026?", "economics"},
		{"f2a3b4c5-d6e7-8901-fabc-12345678901b", "Will the Nairobi Expressway toll increase in 2026?", "economics"},
		{"a3b4c5d6-e7f8-9012-abcd-12345678901c", "Will Kenya win the 2026 Rugby Africa Sevens?", "sports"},
		{"b4c5d6e7-f8a9-0123-bcde-12345678901d", "Will TikTok be banned in Kenya in 2026?", "technology"},
		{"c5d6e7f8-a9b0-1234-cdef-12345678901e", "Will Lake Victoria levels rise above 1135m in 2026?", "weather"},
	}

	for _, m := range markets {
		id := uuid.MustParse(m.id)
		market := &models.Market{
			ID:       id,
			Question: m.question,
			Category: &m.category,
			Status:   models.MarketOpen,
		}
		me.markets[id] = market
		me.pools[id] = amm.NewPool(50000)
		me.engine.RegisterMarket(id, me.makeTradeHandler())
	}
}

func (me *MarketEngine) makeTradeHandler() matching.TradeConsumer {
	return func(trade *models.Trade) error {
		me.mu.Lock()
		defer me.mu.Unlock()

		settleAmount := int64(trade.PriceCents * trade.Quantity)
		me.marketVolumes[trade.MarketID] += settleAmount

		buyerOrder, buyerOk := me.orders[trade.BuyOrderID]
		sellerOrder, sellerOk := me.orders[trade.SellOrderID]
		if buyerOk && sellerOk {
			if err := me.wallet.Settle(buyerOrder.UserID, sellerOrder.UserID, settleAmount, trade.ID.String()); err != nil {
				log.Printf("settle failed for trade %s: %v", trade.ID, err)
			}

			if me.userPositions[buyerOrder.UserID] == nil {
				me.userPositions[buyerOrder.UserID] = make(map[uuid.UUID]*UserPosition)
			}
			if me.userPositions[sellerOrder.UserID] == nil {
				me.userPositions[sellerOrder.UserID] = make(map[uuid.UUID]*UserPosition)
			}

			buyerPos := me.userPositions[buyerOrder.UserID][trade.MarketID]
			if buyerPos == nil {
				buyerPos = &UserPosition{}
				me.userPositions[buyerOrder.UserID][trade.MarketID] = buyerPos
			}
			sellerPos := me.userPositions[sellerOrder.UserID][trade.MarketID]
			if sellerPos == nil {
				sellerPos = &UserPosition{}
				me.userPositions[sellerOrder.UserID][trade.MarketID] = sellerPos
			}

			switch buyerOrder.Side {
			case models.BuyYes:
				buyerPos.YesContracts += int64(trade.Quantity)
				buyerPos.TotalBought += settleAmount
			case models.BuyNo:
				buyerPos.NoContracts += int64(trade.Quantity)
				buyerPos.TotalBought += settleAmount
			}

			switch sellerOrder.Side {
			case models.SellYes:
				sellerPos.YesContracts -= int64(trade.Quantity)
				sellerPos.TotalSold += settleAmount
			case models.SellNo:
				sellerPos.NoContracts -= int64(trade.Quantity)
				sellerPos.TotalSold += settleAmount
			}
		}

		for _, orderID := range []uuid.UUID{trade.BuyOrderID, trade.SellOrderID} {
			if o, ok := me.orders[orderID]; ok && o.Status == models.OrderFilled {
				if holds, ok := me.orderHolds[orderID]; ok {
					for _, h := range holds {
						me.wallet.ReleaseHold(h.UserID, h.HoldID)
					}
					delete(me.orderHolds, orderID)
				}
			}
		}

		return nil
	}
}

func (me *MarketEngine) recordPriceSnapshot(marketID uuid.UUID) {
	prices := me.pools[marketID].Prices()
	snapshot := priceSnapshot{
		YesPrice:  prices.YesPrice,
		NoPrice:   prices.NoPrice,
		Timestamp: time.Now(),
	}
	me.priceHistory[marketID] = append(me.priceHistory[marketID], snapshot)
	if len(me.priceHistory[marketID]) > 200 {
		me.priceHistory[marketID] = me.priceHistory[marketID][len(me.priceHistory[marketID])-200:]
	}
}

func (me *MarketEngine) marketListJSON() []byte {
	me.mu.RLock()
	defer me.mu.RUnlock()

	resp := make([]types.MarketResponse, 0)
	for _, m := range me.markets {
		pool := me.pools[m.ID]
		prices := pool.Prices()
		resp = append(resp, types.MarketResponse{
			ID:       m.ID,
			Question: m.Question,
			Category: m.Category,
			YesPrice: prices.YesPrice,
			NoPrice:  prices.NoPrice,
			Spread:   prices.Spread,
			Volume:   me.marketVolumes[m.ID],
			Status:   string(m.Status),
		})
	}

	msg := map[string]interface{}{
		"type":    "market_update",
		"markets": resp,
	}
	data, _ := json.Marshal(msg)
	return data
}

func (me *MarketEngine) handleBroadcasts() {
	for {
		msg := <-me.broadcast
		me.mu.Lock()
		for client := range me.clients {
			if err := client.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Printf("websocket write error: %v", err)
				client.Close()
				delete(me.clients, client)
			}
		}
		me.mu.Unlock()
	}
}

func (me *MarketEngine) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := me.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}

	me.mu.Lock()
	me.clients[conn] = true
	me.mu.Unlock()

	msg := me.marketListJSON()
	conn.WriteMessage(websocket.TextMessage, msg)
}

func (me *MarketEngine) handleListMarkets(w http.ResponseWriter, r *http.Request) {
	me.mu.RLock()
	defer me.mu.RUnlock()

	resp := make([]types.MarketResponse, 0)
	for _, m := range me.markets {
		pool := me.pools[m.ID]
		prices := pool.Prices()
		resp = append(resp, types.MarketResponse{
			ID:       m.ID,
			Question: m.Question,
			Category: m.Category,
			YesPrice: prices.YesPrice,
			NoPrice:  prices.NoPrice,
			Spread:   prices.Spread,
			Volume:   me.marketVolumes[m.ID],
			Status:   string(m.Status),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (me *MarketEngine) handleGetMarket(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid market id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	m, ok := me.markets[id]
	pool := me.pools[id]
	me.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"market not found"}`, http.StatusNotFound)
		return
	}

	prices := pool.Prices()
	resp := types.MarketResponse{
		ID:       m.ID,
		Question: m.Question,
		Category: m.Category,
		YesPrice: prices.YesPrice,
		NoPrice:  prices.NoPrice,
		Spread:   prices.Spread,
		Volume:   me.marketVolumes[m.ID],
		Status:   string(m.Status),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (me *MarketEngine) handleCreateMarket(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Question string `json:"question"`
		Category string `json:"category"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	id := uuid.New()
	market := &models.Market{
		ID:       id,
		Question: req.Question,
		Category: &req.Category,
		Status:   models.MarketOpen,
	}

	me.mu.Lock()
	me.markets[id] = market
	me.pools[id] = amm.NewPool(50000)
	me.recordPriceSnapshot(id)
	me.mu.Unlock()

	me.engine.RegisterMarket(id, me.makeTradeHandler())

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":       id,
		"question": req.Question,
		"status":   "open",
	})

	go func() {
		me.broadcast <- me.marketListJSON()
	}()
}

const OperatorUserID = "00000000-0000-0000-0000-000000000000"

func (me *MarketEngine) handlePlaceOrder(w http.ResponseWriter, r *http.Request) {
	var req types.OrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.UserID == uuid.Nil {
		http.Error(w, `{"error":"user_id required"}`, http.StatusBadRequest)
		return
	}

	order := &models.Order{
		ID:         uuid.New(),
		UserID:     req.UserID,
		MarketID:   req.MarketID,
		Side:       models.OrderSide(req.Side),
		OrderType:  models.OrderType(req.OrderType),
		PriceCents: req.PriceCents,
		Quantity:   req.Quantity,
		Status:     models.OrderOpen,
		CreatedAt:  time.Now(),
	}

	me.mu.RLock()
	pool, hasPool := me.pools[req.MarketID]
	me.mu.RUnlock()
	if !hasPool {
		http.Error(w, `{"error":"market not found"}`, http.StatusNotFound)
		return
	}

	operatorID := uuid.MustParse(OperatorUserID)
	isBuy := req.Side == "buy_yes" || req.Side == "buy_no"

	var holdEstimate int64 = 1000
	if isBuy {
		switch req.OrderType {
		case "market":
			ammCost := pool.CostToBuy(req.Side, req.Quantity)
			holdEstimate = ammCost + int64(float64(ammCost)*0.1)
		default:
			holdEstimate = int64(req.PriceCents * req.Quantity)
		}
	}

	if req.OrderType == "market" {
		if holdEstimate < 5000 {
			http.Error(w, `{"error":"minimum trade is 50 KSH"}`, http.StatusBadRequest)
			return
		}
		if holdEstimate > 200000 {
			http.Error(w, `{"error":"maximum trade is 2000 KSH"}`, http.StatusBadRequest)
			return
		}
	} else {
		orderValue := int64(req.PriceCents * req.Quantity)
		if orderValue < 5000 {
			http.Error(w, `{"error":"minimum trade is 50 KSH"}`, http.StatusBadRequest)
			return
		}
		if orderValue > 200000 {
			http.Error(w, `{"error":"maximum trade is 2000 KSH"}`, http.StatusBadRequest)
			return
		}
	}

	hold, err := me.wallet.PlaceHold(req.UserID, req.MarketID, holdEstimate)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	holdID := uuid.MustParse(hold.HoldID)

	me.mu.Lock()
	me.orders[order.ID] = order
	me.orderHolds[order.ID] = append(me.orderHolds[order.ID], orderHold{HoldID: holdID, UserID: req.UserID})
	me.mu.Unlock()

	trades, err := me.engine.ProcessOrder(context.Background(), order)
	if err != nil && err != matching.ErrInsufficientLiquidity {
		me.wallet.ReleaseHold(req.UserID, holdID)
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	unfilled := order.Quantity - order.Filled

	if isBuy {
		if holds, ok := me.orderHolds[order.ID]; ok {
			for _, h := range holds {
				me.wallet.ReleaseHold(h.UserID, h.HoldID)
			}
			delete(me.orderHolds, order.ID)
		}
	}

	if unfilled > 0 && req.OrderType == "market" {
		me.mu.Lock()
		pool = me.pools[req.MarketID]

		if me.userPositions[req.UserID] == nil {
			me.userPositions[req.UserID] = make(map[uuid.UUID]*UserPosition)
		}
		pos := me.userPositions[req.UserID][req.MarketID]
		if pos == nil {
			pos = &UserPosition{}
			me.userPositions[req.UserID][req.MarketID] = pos
		}

		switch req.Side {
		case "buy_yes", "buy_no":
			cost, ammFee, err := pool.Buy(req.Side, unfilled)
			if err == nil {
				ammTrade := &models.Trade{
					ID:          uuid.New(),
					MarketID:    req.MarketID,
					BuyOrderID:  order.ID,
					SellOrderID: operatorID,
					PriceCents:  int(cost / int64(unfilled)),
					Quantity:    unfilled,
					ExecutedAt:  time.Now(),
				}
				me.trades = append(me.trades, ammTrade)
				trades = append(trades, ammTrade)
				order.Filled += unfilled
				order.Fee = int(ammFee)
				me.marketVolumes[req.MarketID] += cost

				me.wallet.Settle(req.UserID, operatorID, cost, ammTrade.ID.String())

				if req.Side == "buy_yes" {
					pos.YesContracts += int64(unfilled)
				} else {
					pos.NoContracts += int64(unfilled)
				}
				pos.TotalBought += cost
			}
		case "sell_yes", "sell_no":
			payout, ammFee, err := pool.Sell(req.Side, unfilled)
			if err == nil {
				ammTrade := &models.Trade{
					ID:          uuid.New(),
					MarketID:    req.MarketID,
					BuyOrderID:  operatorID,
					SellOrderID: order.ID,
					PriceCents:  int(payout / int64(unfilled)),
					Quantity:    unfilled,
					ExecutedAt:  time.Now(),
				}
				me.trades = append(me.trades, ammTrade)
				trades = append(trades, ammTrade)
				order.Filled += unfilled
				order.Fee = int(ammFee)
				me.marketVolumes[req.MarketID] += payout

				me.wallet.Settle(operatorID, req.UserID, payout, ammTrade.ID.String())

				if req.Side == "sell_yes" {
					pos.YesContracts -= int64(unfilled)
				} else {
					pos.NoContracts -= int64(unfilled)
				}
				pos.TotalSold += payout
			}
		}
		me.recordPriceSnapshot(req.MarketID)
		me.mu.Unlock()
	}

	if order.Filled >= order.Quantity {
		order.Status = models.OrderFilled
	} else if order.Filled > 0 {
		order.Status = models.OrderPartial
	}

	remaining := order.Quantity - order.Filled
	if remaining > 0 && isBuy && req.OrderType == "limit" {
		remCost := int64(remaining) * int64(req.PriceCents)
		if remCost < 1 {
			remCost = 1000
		}
		newHold, err := me.wallet.PlaceHold(req.UserID, req.MarketID, remCost)
		if err != nil {
			log.Printf("failed to place hold for remaining %d: %v", remCost, err)
		} else {
			newHoldID := uuid.MustParse(newHold.HoldID)
			me.orderHolds[order.ID] = append(me.orderHolds[order.ID], orderHold{HoldID: newHoldID, UserID: req.UserID})
		}
	}

	resp := types.OrderResponse{
		OrderID:  order.ID,
		Status:   string(order.Status),
		Filled:   order.Filled,
		Quantity: order.Quantity,
	}

	for _, t := range trades {
		resp.Trades = append(resp.Trades, types.TradeResult{
			TradeID:    t.ID,
			PriceCents: t.PriceCents,
			Quantity:   t.Quantity,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

	go func() {
		me.broadcast <- me.marketListJSON()
	}()
}

func (me *MarketEngine) handleCancelOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid order id"}`, http.StatusBadRequest)
		return
	}

	me.mu.Lock()
	order, ok := me.orders[id]
	if !ok {
		me.mu.Unlock()
		http.Error(w, `{"error":"order not found"}`, http.StatusNotFound)
		return
	}

	if order.Status == models.OrderFilled || order.Status == models.OrderCanceled {
		me.mu.Unlock()
		http.Error(w, `{"error":"order cannot be cancelled"}`, http.StatusBadRequest)
		return
	}

	order.Status = models.OrderCanceled

	if holds, ok := me.orderHolds[id]; ok {
		for _, h := range holds {
			if err := me.wallet.ReleaseHold(h.UserID, h.HoldID); err != nil {
				log.Printf("failed to release hold %s: %v", h.HoldID, err)
			}
		}
		delete(me.orderHolds, id)
	}
	me.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "cancelled"})
}

func (me *MarketEngine) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid order id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	order, ok := me.orders[id]
	me.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"order not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (me *MarketEngine) handleOrderBook(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid market id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	pool, ok := me.pools[id]
	me.mu.RUnlock()

	if !ok {
		http.Error(w, `{"error":"market not found"}`, http.StatusNotFound)
		return
	}

	prices := pool.Prices()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prices)
}

func (me *MarketEngine) handleGetTrades(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid market id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	defer me.mu.RUnlock()

	var marketTrades []*models.Trade
	for _, t := range me.trades {
		if t.MarketID == id {
			marketTrades = append(marketTrades, t)
		}
	}

	sort.Slice(marketTrades, func(i, j int) bool {
		return marketTrades[i].ExecutedAt.After(marketTrades[j].ExecutedAt)
	})

	if len(marketTrades) > 50 {
		marketTrades = marketTrades[:50]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(marketTrades)
}

func (me *MarketEngine) handleGetPositions(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	defer me.mu.RUnlock()

	positions := me.userPositions[userID]
	type positionResponse struct {
		MarketID     uuid.UUID `json:"market_id"`
		Question     string    `json:"question"`
		Category     *string   `json:"category,omitempty"`
		YesContracts int64     `json:"yes_contracts"`
		NoContracts  int64     `json:"no_contracts"`
		TotalCost    int64     `json:"total_cost"`
		CurrentValue int64     `json:"current_value"`
		PnL          int64     `json:"pnl"`
	}

	resp := make([]positionResponse, 0)
	for marketID, pos := range positions {
		market, ok := me.markets[marketID]
		if !ok {
			continue
		}
		pool := me.pools[marketID]
		prices := pool.Prices()

		currentValue := (pos.YesContracts * int64(prices.YesPrice)) + (pos.NoContracts * int64(prices.NoPrice))
		totalCost := pos.TotalBought - pos.TotalSold
		pnl := currentValue - totalCost

		resp = append(resp, positionResponse{
			MarketID:     marketID,
			Question:     market.Question,
			Category:     market.Category,
			YesContracts: pos.YesContracts,
			NoContracts:  pos.NoContracts,
			TotalCost:    totalCost,
			CurrentValue: currentValue,
			PnL:          pnl,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (me *MarketEngine) handlePriceHistory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid market id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	history := me.priceHistory[id]
	me.mu.RUnlock()

	if history == nil {
		history = []priceSnapshot{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func (me *MarketEngine) handleUserOrders(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid user id"}`, http.StatusBadRequest)
		return
	}

	me.mu.RLock()
	userOrders := make([]*models.Order, 0)
	for _, order := range me.orders {
		if order.UserID == userID {
			userOrders = append(userOrders, order)
		}
	}
	me.mu.RUnlock()

	sort.Slice(userOrders, func(i, j int) bool {
		return userOrders[i].CreatedAt.After(userOrders[j].CreatedAt)
	})

	if userOrders == nil {
		userOrders = []*models.Order{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userOrders)
}

func (me *MarketEngine) handleResolveMarket(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		http.Error(w, `{"error":"invalid market id"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Resolution string `json:"resolution"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Resolution != "yes" && req.Resolution != "no" {
		http.Error(w, `{"error":"resolution must be 'yes' or 'no'"}`, http.StatusBadRequest)
		return
	}

	me.mu.Lock()
	defer me.mu.Unlock()

	m, ok := me.markets[id]
	if !ok {
		http.Error(w, `{"error":"market not found"}`, http.StatusNotFound)
		return
	}
	if m.Status != models.MarketOpen {
		http.Error(w, `{"error":"market is not open"}`, http.StatusBadRequest)
		return
	}

	for userID, positions := range me.userPositions {
		pos, ok := positions[id]
		if !ok {
			continue
		}
		var payout int64
		if req.Resolution == "yes" && pos.YesContracts > 0 {
			payout = pos.YesContracts * 100
		} else if req.Resolution == "no" && pos.NoContracts > 0 {
			payout = pos.NoContracts * 100
		}
		if payout > 0 {
			if err := me.wallet.Deposit(userID, payout); err != nil {
				log.Printf("failed to deposit %d to user %s: %v", payout, userID, err)
			}
		}
	}

	m.Status = models.MarketResolved
	m.Resolution = &req.Resolution
	me.recordPriceSnapshot(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "resolved", "resolution": req.Resolution})

	go func() {
		me.broadcast <- me.marketListJSON()
	}()
}
