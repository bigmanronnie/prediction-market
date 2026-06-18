package types

import "github.com/google/uuid"

type OrderRequest struct {
	UserID    uuid.UUID `json:"user_id"`
	MarketID  uuid.UUID `json:"market_id"`
	Side      string    `json:"side"`
	OrderType string    `json:"order_type"`
	PriceCents int      `json:"price_cents"`
	Quantity  int       `json:"quantity"`
}

type OrderResponse struct {
	OrderID   uuid.UUID `json:"order_id"`
	Status    string    `json:"status"`
	Filled    int       `json:"filled"`
	Quantity  int       `json:"quantity"`
	AveragePrice float64 `json:"average_price,omitempty"`
	Trades    []TradeResult `json:"trades,omitempty"`
}

type TradeResult struct {
	TradeID    uuid.UUID `json:"trade_id"`
	PriceCents int       `json:"price_cents"`
	Quantity   int       `json:"quantity"`
	Side       string    `json:"side"`
}

type MarketResponse struct {
	ID         uuid.UUID `json:"id"`
	Question   string    `json:"question"`
	Category   *string   `json:"category,omitempty"`
	YesPrice   int       `json:"yes_price"`
	NoPrice    int       `json:"no_price"`
	Spread     int       `json:"spread"`
	Volume     int64     `json:"volume"`
	OpenInterest int64   `json:"open_interest"`
	Status     string    `json:"status"`
}

type BalanceResponse struct {
	UserID         uuid.UUID `json:"user_id"`
	AvailableCents int64     `json:"available_cents"`
	HeldCents      int64     `json:"held_cents"`
	TotalCents     int64     `json:"total_cents"`
}

type DepositRequest struct {
	Provider    string `json:"provider"`
	AmountCents int    `json:"amount_cents"`
}

type WithdrawRequest struct {
	Provider    string `json:"provider"`
	AmountCents int    `json:"amount_cents"`
	Phone       string `json:"phone,omitempty"`
}
