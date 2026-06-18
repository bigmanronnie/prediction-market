.PHONY: build clean run-all run-auth run-market run-wallet run-payment run-frontend migrate db-up db-down

GO := $(HOME)/.go/bin/go
GO_FILES := $(shell find backend -name '*.go' -type f)

build: build-auth build-market build-wallet build-payment

build-auth:
	cd backend && CGO_ENABLED=0 $(GO) build -o bin/auth-service ./cmd/auth-service

build-market:
	cd backend && CGO_ENABLED=0 $(GO) build -o bin/market-engine ./cmd/market-engine

build-wallet:
	cd backend && CGO_ENABLED=0 $(GO) build -o bin/wallet-service ./cmd/wallet-service

build-payment:
	cd backend && CGO_ENABLED=0 $(GO) build -o bin/payment-gateway ./cmd/payment-gateway

run-all: build
	./backend/bin/auth-service &
	./backend/bin/market-engine &
	./backend/bin/wallet-service &
	./backend/bin/payment-gateway &

run-auth:
	cd backend && $(GO) run ./cmd/auth-service

run-market:
	cd backend && $(GO) run ./cmd/market-engine

run-wallet:
	cd backend && $(GO) run ./cmd/wallet-service

run-payment:
	cd backend && $(GO) run ./cmd/payment-gateway

db-up:
	docker-compose up -d postgres

db-down:
	docker-compose down

migrate:
	cd backend && $(GO) run ./cmd/migrate

clean:
	rm -f backend/bin/*
	rm -rf frontend/.next frontend/node_modules

tidy:
	cd backend && $(GO) mod tidy

test:
	cd backend && $(GO) test ./...
