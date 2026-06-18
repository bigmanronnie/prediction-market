# Bashiri Markets — Prediction Platform

## Overview

A centralized prediction market platform for Kenya. Users buy/sell YES/NO contracts on real-world outcomes. Built as a monorepo with Go backend services and a Next.js frontend. In-memory state (no DB dependency), designed for local demo/laptop deployment.

## Live Demo

URL: https://certification-enables-stayed-interests.trycloudflare.com

---

## Directory Structure

```
prediction-market/
├── backend/
│   ├── bin/                          # Pre-compiled Go binaries
│   │   ├── auth-service
│   │   ├── market-engine
│   │   ├── wallet-service
│   │   ├── payment-gateway
│   │   └── notification
│   ├── cmd/                          # Service entry points
│   │   ├── auth-service/main.go
│   │   ├── market-engine/main.go     # Main market engine (859 lines)
│   │   ├── wallet-service/main.go
│   │   ├── payment-gateway/main.go
│   │   └── notification/main.go
│   ├── internal/
│   │   ├── amm/
│   │   │   ├── pool.go               # LMSR AMM (176 lines)
│   │   │   └── pool_test.go          # 10 tests
│   │   ├── matching/
│   │   │   ├── engine.go             # Order book matching (209 lines)
│   │   │   └── engine_test.go        # 8 tests
│   │   ├── models/
│   │   │   └── models.go             # Domain types (132 lines)
│   │   └── wallet/
│   │       └── client.go             # Wallet HTTP client (173 lines)
│   ├── pkg/
│   │   ├── middleware/
│   │   │   └── http.go               # CORS, Logger, JWT Auth (111 lines)
│   │   ├── security/
│   │   │   └── security.go           # RateLimiter, Headers, Sanitize (131 lines)
│   │   ├── messaging/
│   │   │   └── events.go             # Event types (40 lines)
│   │   └── types/
│   │       └── api.go                # API request/response types (58 lines)
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── app/
│   │   ├── layout.tsx                # Root layout (server component)
│   │   ├── page.tsx                  # Markets home page
│   │   ├── globals.css               # Tailwind v4 + custom styles
│   │   ├── portfolio/page.tsx        # Portfolio/positions (187 lines)
│   │   ├── admin/page.tsx            # Admin create/resolve (170 lines)
│   │   └── market/[id]/page.tsx      # Market detail page (222 lines)
│   ├── components/
│   │   ├── Header.tsx                # Nav bar + balance + WS status
│   │   ├── MarketCard.tsx            # Card with probability bar + sparkline
│   │   ├── OrderPanel.tsx            # Buy YES/NO form (202 lines)
│   │   ├── PriceChart.tsx            # lightweight-charts price history
│   │   └── Sparkline.tsx             # Tiny SVG sparkline
│   ├── lib/
│   │   └── api.ts                    # All API calls + types (182 lines)
│   ├── stores/
│   │   └── market.ts                 # Zustand store + WebSocket (72 lines)
│   ├── package.json
│   └── next.config.ts
├── infra/
│   ├── docker-compose.yml
│   ├── Dockerfile
│   └── Dockerfile.frontend
├── docs/
│   └── api.md
├── Makefile
└── SUMMARY.md
```

---

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.22.5, stdlib `net/http`, gorilla/websocket v1.5.3 |
| Auth | JWT (golang-jwt/jwt/v5), auto-generated secret |
| Frontend | Next.js 16, Turbopack, Tailwind CSS v4, Zustand, lightweight-charts v5.2.0 |
| Fonts | Geist, Geist Mono |
| Matching | Custom order book (price-time priority) + AMM (LMSR) |
| Currency | KSH, all values in **cents** (divide by 100 for display) |
| Infrastructure | Docker Compose (optional), direct binary execution supported |

---

## Data Models (`backend/internal/models/models.go`)

### Enums

**OrderSide:** `buy_yes`, `sell_yes`, `buy_no`, `sell_no`
**OrderType:** `limit`, `market`
**OrderStatus:** `open`, `filled`, `partial`, `canceled`
**MarketStatus:** `open`, `closed`, `resolved`, `disputed`
**UserStatus:** `active`, `suspended`, `closed`
**PaymentStatus:** `pending`, `completed`, `failed`

### Structs

**User:** `ID, Email, Phone, DisplayName, PasswordHash, Status, KycVerified, CreatedAt`

**Market:** `ID, Question, Category, Status, Resolution, YesPrice, NoPrice, Spread, Volume, OpenInterest, CreatedAt, ResolvedAt`

**Order:** `ID, UserID, MarketID, Side, Type, PriceCents, Quantity, Filled, Fee, FeeCurrency, Status, CreatedAt`

**Trade:** `ID, MarketID, BuyOrderID, SellOrderID, PriceCents, Quantity, Fee, FeeCurrency, ExecutedAt`

**LedgerEntry:** `ID, AccountID, Type, AmountCents, BalanceBefore, BalanceAfter, ReferenceType, ReferenceID, Description, CreatedAt`

**Payment:** `ID, UserID, AmountCents, Currency, Provider, ProviderRef, Status, CreatedAt`

---

## API Endpoints

### Market Engine (port 8082)

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/markets` | List all markets |
| `POST` | `/api/v1/markets` | Create a market `{question, category}` |
| `GET` | `/api/v1/markets/{id}` | Get single market |
| `POST` | `/api/v1/admin/markets/{id}/resolve` | Resolve market `{resolution: "yes"\|"no"}` |
| `POST` | `/api/v1/orders` | Place order (see below) |
| `POST` | `/api/v1/orders/{id}/cancel` | Cancel open order |
| `GET` | `/api/v1/markets/{id}/orderbook` | Get order book snapshot |
| `GET` | `/api/v1/markets/{id}/trades` | Get trade history |
| `GET` | `/api/v1/markets/{id}/price-history` | Get price snapshots (max 200) |
| `GET` | `/api/v1/users/{id}/orders` | List user's orders |
| `GET` | `/api/v1/users/{id}/positions` | List user's positions + P&L |
| `GET` | `/ws` | WebSocket — broadcasts `{type:"market_update", markets:[...]}` |

### Wallet Service (port 8083)

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/v1/wallet/{id}/balance` | Get balance `{available_cents, held_cents, total_cents}` |
| `POST` | `/api/v1/wallet/{id}/deposit` | Deposit `{amount_cents}` |
| `POST` | `/api/v1/wallet/hold` | Hold funds `{user_id, amount_cents, reference}` |
| `POST` | `/api/v1/wallet/release` | Release hold `{hold_id}` |
| `POST` | `/api/v1/wallet/settle` | Transfer funds `{from_id, to_id, amount_cents, reference}` |
| `GET` | `/api/v1/wallet/{id}/ledger` | Get ledger entries |

### Auth Service (port 8081)

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/v1/auth/register` | Register `{email, password}` → `{token, user}` |
| `POST` | `/api/v1/auth/login` | Login `{email, password}` → `{token, user}` |
| `POST` | `/api/v1/auth/otp/send` | Send OTP `{phone}` |
| `POST` | `/api/v1/auth/otp/verify` | Verify OTP `{phone, code}` |
| `GET` | `/api/v1/auth/me` | Get current user (JWT protected) |

### Order Request / Response Shapes

**Place Order Request:**
```json
{
  "user_id": "11111111-1111-1111-1111-111111111111",
  "market_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "side": "buy_yes",
  "order_type": "market",
  "price_cents": 0,
  "quantity": 100
}
```

**Place Order Response:**
```json
{
  "order_id": "uuid",
  "status": "filled",
  "filled": 100,
  "quantity": 100,
  "trades": [
    {"trade_id": "uuid", "price_cents": 55, "quantity": 100}
  ]
}
```

### Position Response
```json
[
  {
    "market_id": "uuid",
    "question": "Will Kenya GDP growth exceed 5% in 2026?",
    "category": "economics",
    "yes_contracts": 100,
    "no_contracts": 0,
    "total_cost": 5500,
    "current_value": 5800,
    "pnl": 300
  }
]
```

---

## Service Architecture

```
┌──────────────┐     HTTP      ┌──────────────────┐
│  Auth Service │◄────────────►│  Frontend (3000)  │
│   (port 8081) │              │  Next.js + WS     │
└──────────────┘              └────────┬─────────┘
                                       │
                          HTTP + WS    │
                                       ▼
┌──────────────┐     HTTP      ┌──────────────────┐
│ Wallet Svc   │◄────────────►│ Market Engine     │
│ (port 8083)  │              │ (port 8082)       │
└──────────────┘              │ ┌─ Matching Eng   │
                              │ ├─ AMM Pool       │
                              │ ├─ WebSocket Hub  │
                              │ ├─ Position Track │
                              │ └─ Price History  │
                              └──────────────────┘
```

The market engine is the central orchestrator:
- Receives orders from frontend
- Calls wallet service to hold funds
- Matches against order book, then routes leftover to AMM
- Records trades, updates positions, broadcasts via WebSocket
- On resolve, iterates all positions and pays winners

---

## Trading Flow (Hold → Match → Release → Settle)

This is the most critical flow. It avoids double-counting with a specific order of operations.

### 1. Place Order (Market Order: Buy YES)

```
User wants to buy 100 YES at market price (~55¢ → 5,500¢ total)
```

**Step-by-step:**

1. **Validate:** Check quantity min (5,000¢) / max (200,000¢), check market is open, check AMM has shares
2. **Hold:** `POST /wallet/hold` → Wallet reserves 5,500¢ from Available, moves to Held
3. **Match against order book:** If limit orders exist at or below market price, match first
4. **Route remainder to AMM:** `ammPool.Buy(side, remainingQty)` → computes cost, adjusts prices
5. **Calculate total cost:** fee = 0.5% (50 bps), cost = sum(order book fills) + AMM cost + fee
6. **Release hold, settle with operator:** 
   - `POST /wallet/release` → Held funds return to Available (but smaller amount)
   - `POST /wallet/settle` → Deducts actual cost from User's Available → adds to Operator's Available
   - *The release-before-settle pattern prevents double-counting: hold reserves, release returns to Available, settle deducts from Available*
7. **Record trade(s), update positions, volume, price history**
8. **Broadcast via WebSocket** → `{type:"market_update", markets:[...]}`

**Buy NO** works the same way but price uses `noPrice`.

### 2. Place Order (Market Order: Sell YES)

Selling to the AMM (no order book sells in market order mode):
- **No hold** — seller receives money, operator pays out
- `ammPool.Sell(yes, qty)` → computes payout
- `POST /wallet/settle operator → user` (operator pays user)
- Records trade, updates positions

### 3. Limit Orders

- Hold funds first
- Add to order book (bids sorted descending, asks sorted ascending)
- Match against existing opposite orders if price crosses
- Rest stays on the book as `open`

### 4. Cancel

- Remove from order book
- Release the hold back to user's Available balance

### 5. Resolve Market

1. Set market status to `resolved`, store `resolution` ("yes" or "no")
2. Iterate all user positions for this market
3. For each position: if winner (YES on yes-resolve, NO on no-resolve), `wallet.Deposit(userId, contracts * 100)` — winners get 100¢ per contract
4. Broadcast via WebSocket

**P&L calculation:** `current_value = (yes_contracts * yesPrice + no_contracts * noPrice)` with AMM prices, `pnl = current_value - total_cost`

---

## AMM (LMSR) — `internal/amm/pool.go`

**Logarithmic Market Scoring Rule**

### State
- `YesShares`: number of YES shares in pool
- `NoShares`: number of NO shares in pool
- `b`: liquidity parameter (default 50,000)
- `feeBasisPoints`: 50 (0.5%)

### Prices
```
yesPrice = exp(YesShares / b) / (exp(YesShares / b) + exp(NoShares / b))
noPrice  = exp(NoShares / b)  / (exp(YesShares / b) + exp(NoShares / b))
```
Prices are converted to cents [1, 99] and clamped. `spread = 100 - yesPrice - noPrice`.

### Cost & Buy
```
cost = b * ln(exp((YesShares + qty)/b) + exp(NoShares/b)) - b * ln(exp(YesShares/b) + exp(NoShares/b))
```
Skips shares that would cross user's max position (100,000 contracts). Fee applied on top: `cost += cost * feeBasisPoints / 10000`.

### Sell
```
payout = amt * cost_per_share (using inverse of CostToBuy)
```
User gives back shares, pool reduces shares, user receives cash.

---

## Order Matching — `internal/matching/engine.go`

### Data Structures
```go
type OrderBook struct {
    Bids []Order  // buy orders, sorted descending by price
    Asks []Order  // sell orders, sorted ascending by price
}
```

### Matching Rules

**Limit Order "buy_yes" @ 55¢:**
1. Walk asks sorted ascending (cheapest first)
2. For each ask: if ask.price ≤ 55¢, match at ask.price
3. Fill partially or fully; if leftover, add to bids

**Market Order "buy_yes":**
1. Walk asks sorted ascending
2. Match at ask prices until filled or book exhausted
3. If insufficient liquidity → return error

**Four sides map to book entries:**
- `buy_yes` → bid for YES (wants to buy YES)
- `sell_yes` → ask for YES (wants to sell YES)
- `buy_no` → bid for NO (wants to buy NO)
- `sell_no` → ask for NO (wants to sell NO)

Trade callbacks fire for each match, recording `BuyOrderID` and `SellOrderID`.

---

## Seeded Markets (15 total, created on startup)

| ID | Question | Category |
|---|---|---|
| `a1b2c3d4-e5f6-7890-abcd-ef1234567890` | Will Kenya's GDP growth exceed 5% in 2026? | economics |
| `b2c3d4e5-f6a7-8901-bcde-f12345678901` | Will Gor Mahia win the next league match? | sports |
| `c3d4e5f6-a7b8-9012-cdef-123456789012` | Will the Kenyan Shilling strengthen against the USD by Dec 2026? | economics |
| `d4e5f6a7-b8c9-0123-defa-123456789013` | Will Kenya qualify for AFCON 2027? | sports |
| `e5f6a7b8-c9d0-1234-efab-234567890123` | Will Raila Odinga win the AUC Chairmanship? | politics |
| `f6a7b8c9-d0e1-2345-fabc-345678901234` | Will M-Pesa revenue exceed KES 150B in FY 2026? | economics |
| `a7b8c9d0-e1f2-3456-abcd-456789012345` | Will the Nairobi Expressway toll reach 500 KSH by 2027? | economics |
| `b8c9d0e1-f2a3-4567-bcde-567890123456` | Will TikTok be banned in Kenya before 2027? | technology |
| `c9d0e1f2-a3b4-5678-cdef-678901234567` | Will Lake Victoria water levels rise above 11.5m in 2026? | weather |
| `d0e1f2a3-b4c5-6789-defa-123456789019` | Will a Kenyan athlete win gold at 2026 Commonwealth Games? | sports |
| `e1f2a3b4-c5d6-7890-efab-234567890120` | Will Kenya beat Uganda in 2026 Rugby Africa Sevens? | sports |
| `f2a3b4c5-d6e7-8901-fabc-345678901230` | Will Kenya's inflation rate drop below 5% by Dec 2026? | economics |
| `a3b4c5d6-e7f8-9012-abcd-456789012341` | Will total rainfall in Nairobi exceed 1000mm in 2026? | weather |
| `b4c5d6e7-f8a9-0123-bcde-567890123452` | Will a Kenyan film win at Africa Movie Academy Awards 2026? | entertainment |
| `c5d6e7f8-a9b0-1234-cdef-678901234563` | Will Kenya host a major international tech conference in 2026? | technology |

---

## WebSocket Protocol

### Connect
```
ws://localhost:8082/ws
```
No auth required (demo mode).

### Server → Client Messages
```json
{
  "type": "market_update",
  "markets": [ ...all current markets... ]
}
```
Broadcast triggers:
- After every trade execution
- After market creation
- After market resolution

### Frontend (Zustand store)
```ts
connect: () => {
  ws = new WebSocket("ws://localhost:8082/ws");
  ws.onmessage = (event) => {
    const data = JSON.parse(event.data);
    if (data.type === "market_update" && data.markets) {
      set({ markets: data.markets });
    }
  };
  ws.onclose = () => setTimeout(reconnect, 3000);
}
```
Auto-reconnects every 3s on disconnect. Falls back to 5s polling.

---

## Security Configuration

| Feature | Details |
|---|---|
| Rate Limiter | Token bucket, 100 req/s, burst 200, per-IP |
| CSP | `default-src 'self'; script-src 'self' 'unsafe-inline'; connect-src 'self' ws: http://localhost:*` |
| X-Frame-Options | `DENY` |
| X-Content-Type-Options | `nosniff` |
| Body Size Limit | 16 KB |
| CORS | Allows `http://localhost:3000` or `ALLOWED_ORIGIN` env var |
| Input Sanitization | Strips `<script>` tags via regex |
| Phone Validation | Kenyan format: `^(\+254|0)[17]\d{8}$` |
| Email Validation | Basic regex |
| KSH Amount Validation | Rejects >= 10^9 cents |

---

## Frontend Component Tree

```
RootLayout (server)
├── metadata: title, description
└── <Header> (client)
│   ├── Logo + "Bashiri"
│   ├── Nav: Markets, Portfolio, Admin
│   ├── Connection indicator (Live/Offline, green/red dot)
│   └── Balance display (KSH)
└── <main> (slot)

Pages:
├── / → Home (client)
│   ├── Search bar
│   ├── Category filter tabs (all/sports/economics/politics/weather/entertainment/technology)
│   ├── <MarketCard>[] — grid of cards
│   │   ├── Question, category badge, volume, sparkline
│   │   ├── Probability bar (green YES / red NO)
│   │   └── "View details →" link to /market/[id]
│   └── <OrderPanel> — sidebar trading form
│       ├── YES/NO toggle
│       ├── Quantity input
│       ├── Cost breakdown
│       └── Validation (min 50 KSH, max 2,000 KSH)
│
├── /portfolio (client)
│   ├── Summary cards: Available, Held, Position Value, Total P&L
│   ├── "Deposit 5,000 KSH" button
│   ├── Open orders list with cancel buttons
│   └── Positions list with P&L per market
│
├── /admin (client)
│   ├── Create market form (question + category dropdown)
│   ├── Success/error toast
│   └── Markets list with YES/NO resolve buttons
│
└── /market/[id] (client)
    ├── Back button
    ├── Market header: question, category, status, volume, prices
    ├── <PriceChart> with lightweight-charts (YES green line, NO red line)
    ├── Trade history table
    └── <OrderPanel> trading form (sticky)
```

---

## Key Constants & Configuration

| Constant | Value |
|---|---|
| Demo User ID | `11111111-1111-1111-1111-111111111111` |
| Operator User ID | `00000000-0000-0000-0000-000000000000` |
| Default Balance | 100,000 KSH (demo user) |
| AMM Liquidity (b) | 50,000 |
| Fee | 50 basis points (0.5%) |
| Min Trade | 5,000¢ (50 KSH) |
| Max Trade | 200,000¢ (2,000 KSH) |
| JWT Expiry | 72 hours |
| Rate Limit | 100 req/s, burst 200 |
| Max Price History | 200 snapshots per market |
| Max Contracts Per User | 100,000 per market side |

### Environment Variables

| Variable | Default | Used By |
|---|---|---|
| `PORT` | 8081/8082/8083 | Respective services |
| `WALLET_URL` | `http://localhost:8083` | Market engine |
| `JWT_SECRET` | auto-generated (32 bytes) | Auth service |
| `ALLOWED_ORIGIN` | `http://localhost:3000` | CORS middleware |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8082` | Frontend |
| `NEXT_PUBLIC_WALLET_URL` | `http://localhost:8083` | Frontend |
| `NEXT_PUBLIC_WS_URL` | `ws://localhost:8082/ws` | Frontend |

---

## Running the Project

### Prerequisites
- Go 1.22+
- Node.js 20+ (for frontend)
- Docker + Docker Compose (optional)

### Option A: Docker Compose
```sh
docker compose up -d
```

### Option B: Direct (recommended for dev)
```sh
# Terminal 1 - Auth
go run ./cmd/auth-service/main.go

# Terminal 2 - Wallet
go run ./cmd/wallet-service/main.go

# Terminal 3 - Market Engine
go run ./cmd/market-engine/main.go

# Terminal 4 - Frontend
cd frontend && npm run dev
```

### Option C: Pre-compiled binaries
```sh
./bin/auth-service &
./bin/wallet-service &
./bin/market-engine &
cd frontend && npm run dev
```

### Testing
```sh
cd backend
go test ./internal/... -v
```
17 tests total: 8 matching engine, 10 AMM pool. All pass.

### Frontend Build
```sh
cd frontend
npm run build    # Production build (Turbopack + TypeScript check)
npm run dev      # Dev server with HMR
```

---

## Ports Summary

| Service | Port | URL |
|---|---|---|
| Frontend (Next.js) | 3000 | http://localhost:3000 |
| Market Engine | 8082 | http://localhost:8082 |
| Wallet Service | 8083 | http://localhost:8083 |
| Auth Service | 8081 | http://localhost:8081 |

---

## Known Limitations

- **In-memory state** — all data lost on restart. PostgreSQL schema exists in `infra/` but not wired up.
- **No real M-Pesa** — payment gateway stubs the Daraja API.
- **No real auth for demo** — hardcoded demo user ID; JWT auth is functional but not enforced on market engine.
- **No KYC flow** — user status and `kyc_verified` flag exist in model but no validation.
- **Single operator wallet** — all AMM trades go through `00000000-0000-0000-0000-000000000000`.
- **No pagination** — markets, trades, orders returned in full arrays.
