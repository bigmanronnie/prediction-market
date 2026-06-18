package amm

import (
	"fmt"
	"math"
)

const (
	FeeBasisPoints = 50 // 0.5% fee
	MinPrice       = 1  // 1 cent minimum
	MaxPrice       = 99 // 99 cents maximum (can't be 0 or 100 in binary)
)

type AMMPool struct {
	YesShares int64
	NoShares  int64
	Liquidity float64 // b parameter - liquidity factor
}

type PriceResult struct {
	YesPrice int // cents
	NoPrice  int // cents
	Spread   int // cents
	Fee      int // cents per contract
}

func NewPool(liquidity float64) *AMMPool {
	return &AMMPool{
		YesShares: 0,
		NoShares:  0,
		Liquidity: liquidity,
	}
}

func (p *AMMPool) Prices() PriceResult {
	y := float64(p.YesShares)
	n := float64(p.NoShares)
	b := p.Liquidity

	expY := math.Exp(y / b)
	expN := math.Exp(n / b)
	total := expY + expN

	if total == 0 {
		return PriceResult{YesPrice: 50, NoPrice: 50, Spread: 0, Fee: 0}
	}

	yesPrice := int(math.Round(100 * expY / total))
	noPrice := int(math.Round(100 * expN / total))

	if yesPrice < MinPrice {
		yesPrice = MinPrice
	}
	if yesPrice > MaxPrice {
		yesPrice = MaxPrice
	}
	if noPrice < MinPrice {
		noPrice = MinPrice
	}
	if noPrice > MaxPrice {
		noPrice = MaxPrice
	}

	spread := 100 - yesPrice - noPrice
	if spread < 0 {
		spread = 0
	}

	fee := int(math.Round(float64(FeeBasisPoints) / 10000 * 100))

	return PriceResult{
		YesPrice: yesPrice,
		NoPrice:  noPrice,
		Spread:   spread,
		Fee:      fee,
	}
}

func (p *AMMPool) CostToBuy(side string, quantity int) int64 {
	y := float64(p.YesShares)
	n := float64(p.NoShares)
	b := p.Liquidity

	expY := math.Exp(y / b)
	expN := math.Exp(n / b)
	total := expY + expN

	var cost float64
	q := float64(quantity)

	switch side {
	case "buy_yes":
		newExpY := math.Exp((y + q) / b)
		newTotal := newExpY + expN
		cost = b * math.Log(newTotal/total)
	case "buy_no":
		newExpN := math.Exp((n + q) / b)
		newTotal := expY + newExpN
		cost = b * math.Log(newTotal/total)
	}

	costCents := int64(math.Round(cost * 100))
	fee := int64(math.Round(float64(costCents) * float64(FeeBasisPoints) / 10000))
	return costCents + fee
}

func (p *AMMPool) Buy(side string, quantity int) (costCents int64, feeCents int64, err error) {
	cost := p.CostToBuy(side, quantity)
	fee := int64(math.Round(float64(cost) * float64(FeeBasisPoints) / 10000))

	switch side {
	case "buy_yes":
		p.YesShares += int64(quantity)
	case "buy_no":
		p.NoShares += int64(quantity)
	}

	return cost, fee, nil
}

func (p *AMMPool) PayoutOnSell(side string, quantity int) int64 {
	y := float64(p.YesShares)
	n := float64(p.NoShares)
	b := p.Liquidity
	q := float64(quantity)

	expY := math.Exp(y / b)
	expN := math.Exp(n / b)
	total := expY + expN

	var payout float64
	switch side {
	case "sell_yes":
		if p.YesShares < int64(quantity) {
			return 0
		}
		newExpY := math.Exp((y - q) / b)
		newTotal := newExpY + expN
		payout = b * math.Log(total/newTotal)
	case "sell_no":
		if p.NoShares < int64(quantity) {
			return 0
		}
		newExpN := math.Exp((n - q) / b)
		newTotal := expY + newExpN
		payout = b * math.Log(total/newTotal)
	}

	payoutCents := int64(math.Round(payout * 100))
	fee := int64(math.Round(float64(payoutCents) * float64(FeeBasisPoints) / 10000))
	if payoutCents-fee < 0 {
		return 0
	}
	return payoutCents - fee
}

func (p *AMMPool) Sell(side string, quantity int) (payoutCents int64, feeCents int64, err error) {
	payout := p.PayoutOnSell(side, quantity)
	fee := int64(math.Round(float64(payout) * float64(FeeBasisPoints) / 10000))
	netPayout := payout - fee

	switch side {
	case "sell_yes":
		if p.YesShares < int64(quantity) {
			return 0, 0, fmt.Errorf("insufficient pool shares")
		}
		p.YesShares -= int64(quantity)
	case "sell_no":
		if p.NoShares < int64(quantity) {
			return 0, 0, fmt.Errorf("insufficient pool shares")
		}
		p.NoShares -= int64(quantity)
	}

	return netPayout, fee, nil
}
