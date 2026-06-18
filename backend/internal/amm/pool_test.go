package amm

import (
	"testing"
)

func TestNewPool(t *testing.T) {
	p := NewPool(50000)
	if p.Liquidity != 50000 {
		t.Errorf("expected liquidity 50000, got %f", p.Liquidity)
	}
}

func TestPricesInitial(t *testing.T) {
	p := NewPool(50000)
	prices := p.Prices()
	if prices.YesPrice+prices.NoPrice > 100 {
		t.Errorf("sum of prices exceeds 100: %d+%d=%d", prices.YesPrice, prices.NoPrice, prices.YesPrice+prices.NoPrice)
	}
}

func TestCostToBuy(t *testing.T) {
	p := NewPool(50000)
	cost := p.CostToBuy("buy_yes", 100)
	if cost <= 0 {
		t.Errorf("expected positive cost, got %d", cost)
	}

	noCost := p.CostToBuy("buy_no", 100)
	if noCost <= 0 {
		t.Errorf("expected positive cost for no, got %d", noCost)
	}
}

func TestBuy(t *testing.T) {
	p := NewPool(50000)
	initialYes := p.YesShares
	initialNo := p.NoShares

	cost, fee, err := p.Buy("buy_yes", 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cost <= 0 {
		t.Errorf("expected positive cost, got %d", cost)
	}
	if fee <= 0 {
		t.Errorf("expected positive fee, got %d", fee)
	}
	if p.YesShares != initialYes+100 {
		t.Errorf("expected yes shares %d, got %d", initialYes+100, p.YesShares)
	}
	if p.NoShares != initialNo {
		t.Errorf("expected no shares unchanged %d, got %d", initialNo, p.NoShares)
	}
}

func TestPricesAfterTrades(t *testing.T) {
	p := NewPool(5000)
	p.Buy("buy_yes", 1000)
	prices := p.Prices()
	if prices.YesPrice < 1 || prices.YesPrice > 99 {
		t.Errorf("yes price out of range: %d", prices.YesPrice)
	}
	if prices.NoPrice < 1 || prices.NoPrice > 99 {
		t.Errorf("no price out of range: %d", prices.NoPrice)
	}
}

func TestFeeBasisPoints(t *testing.T) {
	if FeeBasisPoints != 50 {
		t.Errorf("expected FeeBasisPoints 50, got %d", FeeBasisPoints)
	}
}

func TestSell(t *testing.T) {
	p := NewPool(50000)
	p.YesShares = 10000
	p.NoShares = 10000

	payout, fee, err := p.Sell("sell_yes", 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payout <= 0 {
		t.Errorf("expected positive payout, got %d", payout)
	}
	if fee <= 0 {
		t.Errorf("expected positive fee, got %d", fee)
	}
	if p.YesShares != 9900 {
		t.Errorf("expected YesShares 9900, got %d", p.YesShares)
	}
}

func TestSellInsufficientShares(t *testing.T) {
	p := NewPool(50000)
	p.YesShares = 50

	_, _, err := p.Sell("sell_yes", 100)
	if err == nil {
		t.Error("expected error for insufficient shares")
	}
}

func TestPayoutOnSell(t *testing.T) {
	p := NewPool(50000)
	p.Buy("buy_yes", 1000)
	p.Buy("buy_no", 1000)

	payout := p.PayoutOnSell("sell_yes", 500)
	if payout <= 0 {
		t.Errorf("expected positive payout, got %d", payout)
	}

	payoutNo := p.PayoutOnSell("sell_no", 500)
	if payoutNo <= 0 {
		t.Errorf("expected positive payout for sell_no, got %d", payoutNo)
	}
}

func TestBuyThenSellRoundTrip(t *testing.T) {
	p := NewPool(50000)

	cost, _, _ := p.Buy("buy_yes", 100)
	payout, _, _ := p.Sell("sell_yes", 100)

	if payout >= cost {
		t.Errorf("expected payout (%d) < cost (%d) due to fees", payout, cost)
	}
}
