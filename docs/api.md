# Prediction Market Platform API

## Base URLs
| Service | Port | Base Path |
|---------|------|-----------|
| Auth Service | 8081 | `/api/v1/auth` |
| Market Engine | 8082 | `/api/v1` |
| Wallet Service | 8083 | `/api/v1/wallet` |
| Payment Gateway | 8084 | `/api/v1/payments` |

## Auth Service

### Register
```
POST /api/v1/auth/register
{ "phone": "+254712345678", "password": "securepass" }
→ { "token": "jwt...", "user": { "id": "uuid", "phone": "+254..." } }
```

### Login
```
POST /api/v1/auth/login
{ "phone": "+254712345678", "password": "securepass" }
→ { "token": "jwt...", "user": { "id": "uuid", "phone": "+254..." } }
```

### Send OTP
```
POST /api/v1/auth/otp/send
{ "phone": "+254712345678" }
→ { "message": "OTP sent", "otp": "123456" }
```

## Market Engine

### List Markets
```
GET /api/v1/markets
→ [{ "id": "uuid", "question": "...", "yes_price": 45, "no_price": 55, "spread": 0, "status": "open" }]
```

### Get Market
```
GET /api/v1/markets/{id}
→ { "id": "uuid", "question": "...", "yes_price": 45, ... }
```

### Create Market (Admin)
```
POST /api/v1/markets
{ "question": "Will X happen?", "category": "politics" }
→ { "id": "uuid", "question": "...", "status": "open" }
```

### Place Order
```
POST /api/v1/orders
{ "market_id": "uuid", "side": "buy_yes", "order_type": "limit", "price_cents": 45, "quantity": 100 }
→ { "order_id": "uuid", "status": "open", "filled": 0, "quantity": 100, "trades": [] }
```

### Get Order Book
```
GET /api/v1/markets/{id}/orderbook
→ { "yes_price": 45, "no_price": 55, "spread": 0, "fee": 0 }
```

## Wallet Service

### Get Balance
```
GET /api/v1/wallet/balance
→ { "user_id": "uuid", "available_cents": 10000, "held_cents": 0, "total_cents": 10000 }
```

### Deposit
```
POST /api/v1/wallet/deposit
{ "provider": "mpesa", "amount_cents": 10000 }
→ { "status": "completed", "amount_cents": 10000, "available_cents": 10000 }
```

### Withdraw
```
POST /api/v1/wallet/withdraw
{ "provider": "mpesa", "amount_cents": 5000, "phone": "+254712345678" }
→ { "status": "initiated", "amount_cents": 5000, "available_cents": 5000 }
```

## Payment Gateway

### M-Pesa STK Push
```
POST /api/v1/payments/mpesa/stkpush
{ "phone": "+254712345678", "amount": 100, "reference": "DEP123" }
→ { "success": true, "checkout_request_id": "ws_CO_...", ... }
```

### M-Pesa Callback (from Safaricom)
```
POST /api/v1/payments/mpesa/callback
{ "Body": { "stkCallback": { "ResultCode": 0, ... } } }
→ { "status": "ok" }
```
