package matching

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/bashiri/prediction-market/internal/models"
)

func TestNewEngine(t *testing.T) {
	e := NewEngine()
	if e == nil {
		t.Fatal("expected non-nil engine")
	}
}

func TestRegisterMarket(t *testing.T) {
	e := NewEngine()
	mid := uuid.New()
	tradeCount := 0
	e.RegisterMarket(mid, func(trade *models.Trade) error {
		tradeCount++
		return nil
	})

	o := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.BuyYes,
		OrderType:  models.LimitOrder,
		PriceCents: 50,
		Quantity:   100,
		Status:     models.OrderOpen,
	}

	trades, err := e.ProcessOrder(context.Background(), o)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(trades) != 0 {
		t.Errorf("expected 0 trades, got %d", len(trades))
	}
	if tradeCount != 0 {
		t.Errorf("expected 0 consumer calls, got %d", tradeCount)
	}
}

func TestMatchLimitOrder(t *testing.T) {
	e := NewEngine()
	mid := uuid.New()
	tradeCount := 0
	e.RegisterMarket(mid, func(trade *models.Trade) error {
		tradeCount++
		return nil
	})

	// Sell order goes to Asks (sell yes)
	sellOrder := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.SellYes,
		OrderType:  models.LimitOrder,
		PriceCents: 45,
		Quantity:   50,
		Status:     models.OrderOpen,
	}

	// Buy order matches against Asks (buy yes)
	buyOrder := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.BuyYes,
		OrderType:  models.LimitOrder,
		PriceCents: 45,
		Quantity:   100,
		Status:     models.OrderOpen,
	}

	e.ProcessOrder(context.Background(), sellOrder)
	trades, err := e.ProcessOrder(context.Background(), buyOrder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(trades) != 1 {
		t.Errorf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].Quantity != 50 {
		t.Errorf("expected quantity 50, got %d", trades[0].Quantity)
	}
	if tradeCount != 1 {
		t.Errorf("expected 1 consumer call, got %d", tradeCount)
	}
}

func TestPartialFill(t *testing.T) {
	e := NewEngine()
	mid := uuid.New()
	e.RegisterMarket(mid, func(trade *models.Trade) error { return nil })

	sellOrder := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.SellYes,
		OrderType:  models.LimitOrder,
		PriceCents: 45,
		Quantity:   30,
		Status:     models.OrderOpen,
	}

	buyOrder := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.BuyYes,
		OrderType:  models.LimitOrder,
		PriceCents: 45,
		Quantity:   100,
		Status:     models.OrderOpen,
	}

	e.ProcessOrder(context.Background(), sellOrder)
	trades, err := e.ProcessOrder(context.Background(), buyOrder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(trades) != 1 {
		t.Errorf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].Quantity != 30 {
		t.Errorf("expected partial fill of 30, got %d", trades[0].Quantity)
	}
	if buyOrder.Status != models.OrderPartial {
		t.Errorf("expected buy order status partial, got %s", buyOrder.Status)
	}
	if buyOrder.Filled != 30 {
		t.Errorf("expected buy order filled 30, got %d", buyOrder.Filled)
	}
}

func TestMarketOrderInsufficientLiquidity(t *testing.T) {
	e := NewEngine()
	mid := uuid.New()
	e.RegisterMarket(mid, func(trade *models.Trade) error { return nil })

	o := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.BuyYes,
		OrderType:  models.MarketOrder,
		PriceCents: 50,
		Quantity:   100,
		Status:     models.OrderOpen,
	}

	_, err := e.ProcessOrder(context.Background(), o)
	if err != ErrInsufficientLiquidity {
		t.Errorf("expected ErrInsufficientLiquidity, got %v", err)
	}
}

func TestInvalidOrder(t *testing.T) {
	e := NewEngine()
	mid := uuid.New()
	e.RegisterMarket(mid, func(trade *models.Trade) error { return nil })

	o := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.BuyYes,
		OrderType:  models.LimitOrder,
		PriceCents: 0,
		Quantity:   0,
		Status:     models.OrderOpen,
	}

	_, err := e.ProcessOrder(context.Background(), o)
	if err != ErrInvalidOrder {
		t.Errorf("expected ErrInvalidOrder, got %v", err)
	}
}

func TestBuyNoAgainstAsk(t *testing.T) {
	e := NewEngine()
	mid := uuid.New()
	e.RegisterMarket(mid, func(trade *models.Trade) error { return nil })

	sellNo := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.SellNo,
		OrderType:  models.LimitOrder,
		PriceCents: 55,
		Quantity:   40,
		Status:     models.OrderOpen,
	}

	buyNo := &models.Order{
		ID:         uuid.New(),
		UserID:     uuid.New(),
		MarketID:   mid,
		Side:       models.BuyNo,
		OrderType:  models.LimitOrder,
		PriceCents: 55,
		Quantity:   40,
		Status:     models.OrderOpen,
	}

	e.ProcessOrder(context.Background(), sellNo)
	trades, err := e.ProcessOrder(context.Background(), buyNo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(trades) != 1 {
		t.Errorf("expected 1 trade, got %d", len(trades))
	}
	if trades[0].Quantity != 40 {
		t.Errorf("expected quantity 40, got %d", trades[0].Quantity)
	}
}
