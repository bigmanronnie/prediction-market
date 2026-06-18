package messaging

import "github.com/google/uuid"

type EventType string

const (
	EventOrderPlaced   EventType = "order.placed"
	EventTradeExecuted EventType = "trade.executed"
	EventMarketResolved EventType = "market.resolved"
	EventDepositConfirmed EventType = "deposit.confirmed"
	EventWithdrawalInit    EventType = "withdrawal.initiated"
)

type Event struct {
	Type      EventType   `json:"type"`
	MarketID  *uuid.UUID  `json:"market_id,omitempty"`
	UserID    *uuid.UUID  `json:"user_id,omitempty"`
	Payload   interface{} `json:"payload"`
	Timestamp int64       `json:"timestamp"`
}

type TradeEvent struct {
	TradeID    uuid.UUID `json:"trade_id"`
	MarketID   uuid.UUID `json:"market_id"`
	BuyerID    uuid.UUID `json:"buyer_id"`
	SellerID   uuid.UUID `json:"seller_id"`
	PriceCents int       `json:"price_cents"`
	Quantity   int       `json:"quantity"`
}

type OrderEvent struct {
	OrderID    uuid.UUID `json:"order_id"`
	UserID     uuid.UUID `json:"user_id"`
	MarketID   uuid.UUID `json:"market_id"`
	Side       string    `json:"side"`
	PriceCents int       `json:"price_cents"`
	Quantity   int       `json:"quantity"`
	Status     string    `json:"status"`
}
