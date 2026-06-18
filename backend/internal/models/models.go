package models

import (
	"time"

	"github.com/google/uuid"
)

type OrderSide string

const (
	BuyYes  OrderSide = "buy_yes"
	SellYes OrderSide = "sell_yes"
	BuyNo   OrderSide = "buy_no"
	SellNo  OrderSide = "sell_no"
)

type OrderType string

const (
	LimitOrder  OrderType = "limit"
	MarketOrder OrderType = "market"
)

type OrderStatus string

const (
	OrderOpen     OrderStatus = "open"
	OrderFilled   OrderStatus = "filled"
	OrderPartial  OrderStatus = "partial"
	OrderCanceled OrderStatus = "canceled"
)

type MarketStatus string

const (
	MarketOpen     MarketStatus = "open"
	MarketClosed   MarketStatus = "closed"
	MarketResolved MarketStatus = "resolved"
	MarketDisputed MarketStatus = "disputed"
)

type UserStatus string

const (
	UserActive   UserStatus = "active"
	UserSuspended UserStatus = "suspended"
	UserClosed   UserStatus = "closed"
)

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentCompleted PaymentStatus = "completed"
	PaymentFailed    PaymentStatus = "failed"
)

type User struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Phone        string     `json:"phone" db:"phone"`
	Email        *string    `json:"email,omitempty" db:"email"`
	PasswordHash *string    `json:"-" db:"password_hash"`
	KYCLevel     int        `json:"kyc_level" db:"kyc_level"`
	Status       UserStatus `json:"status" db:"status"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

type Market struct {
	ID              uuid.UUID    `json:"id" db:"id"`
	Question        string       `json:"question" db:"question"`
	Category        *string      `json:"category,omitempty" db:"category"`
	ResolutionSource *string     `json:"resolution_source,omitempty" db:"resolution_source"`
	Status          MarketStatus `json:"status" db:"status"`
	OpensAt         *time.Time   `json:"opens_at,omitempty" db:"opens_at"`
	ClosesAt        *time.Time   `json:"closes_at,omitempty" db:"closes_at"`
	ResolvesAt      *time.Time   `json:"resolves_at,omitempty" db:"resolves_at"`
	Resolution      *string      `json:"resolution,omitempty" db:"resolution"`
	CreatedAt       time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at" db:"updated_at"`
}

type Order struct {
	ID         uuid.UUID   `json:"id" db:"id"`
	UserID     uuid.UUID   `json:"user_id" db:"user_id"`
	MarketID   uuid.UUID   `json:"market_id" db:"market_id"`
	Side       OrderSide   `json:"side" db:"side"`
	OrderType  OrderType   `json:"order_type" db:"order_type"`
	PriceCents int         `json:"price_cents" db:"price_cents"`
	Quantity   int         `json:"quantity" db:"quantity"`
	Filled     int         `json:"filled" db:"filled"`
	Fee        int         `json:"fee" db:"fee"`
	Status     OrderStatus `json:"status" db:"status"`
	CreatedAt  time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at" db:"updated_at"`
}

type Trade struct {
	ID          uuid.UUID `json:"id" db:"id"`
	MarketID    uuid.UUID `json:"market_id" db:"market_id"`
	BuyOrderID  uuid.UUID `json:"buy_order_id" db:"buy_order_id"`
	SellOrderID uuid.UUID `json:"sell_order_id" db:"sell_order_id"`
	PriceCents  int       `json:"price_cents" db:"price_cents"`
	Quantity    int       `json:"quantity" db:"quantity"`
	ExecutedAt  time.Time `json:"executed_at" db:"executed_at"`
}

type LedgerEntry struct {
	ID              uuid.UUID `json:"id" db:"id"`
	UserID          uuid.UUID `json:"user_id" db:"user_id"`
	Type            string    `json:"type" db:"type"`
	DebitCents      int64     `json:"debit_cents" db:"debit_cents"`
	CreditCents     int64     `json:"credit_cents" db:"credit_cents"`
	BalanceAfterCents int64   `json:"balance_after_cents" db:"balance_after_cents"`
	ReferenceID     *uuid.UUID `json:"reference_id,omitempty" db:"reference_id"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

type Payment struct {
	ID          uuid.UUID      `json:"id" db:"id"`
	UserID      uuid.UUID      `json:"user_id" db:"user_id"`
	Provider    string         `json:"provider" db:"provider"`
	Type        string         `json:"type" db:"type"`
	AmountCents int            `json:"amount_cents" db:"amount_cents"`
	FeeCents    int            `json:"fee_cents" db:"fee_cents"`
	Status      PaymentStatus  `json:"status" db:"status"`
	ProviderRef *string        `json:"provider_ref,omitempty" db:"provider_ref"`
	Metadata    *[]byte        `json:"metadata,omitempty" db:"metadata"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at" db:"updated_at"`
}
