package matching

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/bashiri/prediction-market/internal/models"
)

var (
	ErrInsufficientLiquidity = errors.New("insufficient liquidity")
	ErrMarketNotOpen         = errors.New("market is not open")
	ErrInvalidOrder          = errors.New("invalid order")
)

type Engine struct {
	mu     sync.RWMutex
	books  map[uuid.UUID]*OrderBook
	ams    map[uuid.UUID]TradeConsumer
}

type TradeConsumer func(trade *models.Trade) error

type OrderBook struct {
	MarketID uuid.UUID
	Bids     []*models.Order // buy_yes / sell_no
	Asks     []*models.Order // sell_yes / buy_no
}

func NewEngine() *Engine {
	return &Engine{
		books: make(map[uuid.UUID]*OrderBook),
		ams:   make(map[uuid.UUID]TradeConsumer),
	}
}

func (e *Engine) RegisterMarket(marketID uuid.UUID, consumer TradeConsumer) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.books[marketID] = &OrderBook{
		MarketID: marketID,
		Bids:     make([]*models.Order, 0),
		Asks:     make([]*models.Order, 0),
	}
	e.ams[marketID] = consumer
}

func (e *Engine) ProcessOrder(ctx context.Context, o *models.Order) ([]*models.Trade, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	book, ok := e.books[o.MarketID]
	if !ok {
		return nil, ErrMarketNotOpen
	}

	if o.Quantity <= 0 {
		return nil, ErrInvalidOrder
	}
	if o.OrderType == models.LimitOrder && (o.PriceCents < 1 || o.PriceCents > 99) {
		return nil, ErrInvalidOrder
	}

	switch o.OrderType {
	case models.MarketOrder:
		return e.matchMarketOrder(book, o)
	case models.LimitOrder:
		return e.matchLimitOrder(book, o)
	default:
		return nil, ErrInvalidOrder
	}
}

func (e *Engine) matchLimitOrder(book *OrderBook, o *models.Order) ([]*models.Trade, error) {
	var trades []*models.Trade
	remaining := o.Quantity

	switch o.Side {
	case models.BuyYes, models.BuyNo:
		trades, remaining = e.matchOrders(book.Asks, o, remaining, true, false)
	case models.SellYes, models.SellNo:
		trades, remaining = e.matchOrders(book.Bids, o, remaining, false, false)
	}

	if remaining > 0 {
		o.Filled = o.Quantity - remaining
		if o.Filled > 0 {
			o.Status = models.OrderPartial
		}
		book.addOrder(o)
	} else {
		o.Filled = o.Quantity
		o.Status = models.OrderFilled
	}

	for _, t := range trades {
		if cb, ok := e.ams[o.MarketID]; ok {
			if err := cb(t); err != nil {
				return trades, err
			}
		}
	}

	return trades, nil
}

func (e *Engine) matchMarketOrder(book *OrderBook, o *models.Order) ([]*models.Trade, error) {
	var trades []*models.Trade
	remaining := o.Quantity

	switch o.Side {
	case models.BuyYes, models.BuyNo:
		trades, remaining = e.matchOrders(book.Asks, o, remaining, true, true)
	case models.SellYes, models.SellNo:
		trades, remaining = e.matchOrders(book.Bids, o, remaining, false, true)
	}

	if remaining > 0 {
		return trades, ErrInsufficientLiquidity
	}

	o.Filled = o.Quantity
	o.Status = models.OrderFilled

	for _, t := range trades {
		if cb, ok := e.ams[o.MarketID]; ok {
			if err := cb(t); err != nil {
				return trades, err
			}
		}
	}

	return trades, nil
}

func (e *Engine) matchOrders(orders []*models.Order, o *models.Order, remaining int, isBuy bool, isMarket bool) ([]*models.Trade, int) {
	var trades []*models.Trade

	sort.Slice(orders, func(i, j int) bool {
		if isBuy {
			return orders[i].PriceCents < orders[j].PriceCents
		}
		return orders[i].PriceCents > orders[j].PriceCents
	})

	for i := 0; i < len(orders) && remaining > 0; i++ {
		existing := orders[i]
		if existing.Status != models.OrderOpen && existing.Status != models.OrderPartial {
			continue
		}

		available := existing.Quantity - existing.Filled
		if available <= 0 {
			continue
		}

		if isMarket || (isBuy && o.PriceCents >= existing.PriceCents) ||
			(!isBuy && o.PriceCents <= existing.PriceCents) {
			matchQty := min(remaining, available)
			price := existing.PriceCents

			trade := &models.Trade{
				ID:          uuid.New(),
				MarketID:    o.MarketID,
				BuyOrderID:  existing.ID,
				SellOrderID: o.ID,
				PriceCents:  price,
				Quantity:    matchQty,
				ExecutedAt:  time.Now(),
			}

			if isBuy {
				trade.BuyOrderID = o.ID
				trade.SellOrderID = existing.ID
			}

			trades = append(trades, trade)
			remaining -= matchQty
			existing.Filled += matchQty

			if existing.Filled >= existing.Quantity {
				existing.Status = models.OrderFilled
			} else {
				existing.Status = models.OrderPartial
			}
		}
	}

	return trades, remaining
}

func (ob *OrderBook) addOrder(o *models.Order) {
	switch o.Side {
	case models.BuyYes, models.BuyNo:
		ob.Bids = append(ob.Bids, o)
		sort.Slice(ob.Bids, func(i, j int) bool {
			return ob.Bids[i].PriceCents > ob.Bids[j].PriceCents
		})
	case models.SellYes, models.SellNo:
		ob.Asks = append(ob.Asks, o)
		sort.Slice(ob.Asks, func(i, j int) bool {
			return ob.Asks[i].PriceCents < ob.Asks[j].PriceCents
		})
	}
}
