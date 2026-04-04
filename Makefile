.PHONY: infra-up infra-down dev-tenant logs-tenant migrate-tenant test-tenant

# ── Infrastructure ────────────────────────────────────────────────────────────
infra-up:
	docker compose up -d postgres redis kafka zookeeper
	@echo "Waiting for postgres to be ready..."
	@until docker compose exec postgres pg_isready -U fp_user -d fashion_platform; do sleep 2; done
	@echo "✓ Infrastructure is up"

infra-down:
	docker compose down

infra-reset:
	docker compose down -v
	docker compose up -d postgres redis kafka zookeeper

# ── tenant-service ────────────────────────────────────────────────────────────
migrate-tenant:
	migrate -path services/tenant-service/migrations \
		-database "postgres://fp_user:fp_pass@localhost:5432/fashion_platform?sslmode=disable" up

migrate-tenant-down:
	migrate -path services/tenant-service/migrations \
		-database "postgres://fp_user:fp_pass@localhost:5432/fashion_platform?sslmode=disable" down

dev-tenant:
	cd services/tenant-service && air

test-tenant:
	cd services/tenant-service && go test ./... -v -race -count=1

build-tenant:
	cd services/tenant-service && go build -o bin/tenant-service ./cmd/main.go

logs-tenant:
	docker compose logs -f tenant-service

# ── auth-service ──────────────────────────────────────────────────────────────
migrate-auth:
	migrate -path services/auth-service/migrations \
		-database "postgres://fp_user:fp_pass@localhost:5432/fashion_platform?sslmode=disable" up

migrate-auth-down:
	migrate -path services/auth-service/migrations \
		-database "postgres://fp_user:fp_pass@localhost:5432/fashion_platform?sslmode=disable" down

dev-auth:
	cd services/auth-service && go run ./cmd/main.go

test-auth:
	cd services/auth-service && go test ./... -v -race -count=1

# ── user-service ──────────────────────────────────────────────────────────────
migrate-user:
	migrate -path services/user-service/migrations \
		-database "postgres://fp_user:fp_pass@localhost:5432/fashion_platform?sslmode=disable" up

migrate-user-down:
	migrate -path services/user-service/migrations \
		-database "postgres://fp_user:fp_pass@localhost:5432/fashion_platform?sslmode=disable" down

dev-user:
	cd services/user-service && go run ./cmd/main.go

test-user:
	cd services/user-service && go test ./... -v -race -count=1

# ── product-service ───────────────────────────────────────────────────────────
dev-product:
	cd services/product-service && go run ./cmd/main.go

test-product:
	cd services/product-service && go test ./... -v -race -count=1

# ── api-gateway ───────────────────────────────────────────────────────────────
dev-gateway:
	cd services/api-gateway && go run ./cmd/main.go

dev-all:
	@echo "Start each service in separate terminals:"
	@echo "  make dev-gateway"
	@echo "  make dev-tenant"
	@echo "  make dev-auth"
	@echo "  make dev-user"
	@echo "  make dev-product"

# ── inventory-service ─────────────────────────────────────────────────────────
dev-inventory:
	cd services/inventory-service && go run ./cmd/main.go

test-inventory:
	cd services/inventory-service && go test ./... -v -race -count=1
# ── cart-service ──────────────────────────────────────────────────────────────
migrate-cart:
	sudo -u postgres psql -d inventory_db -f services/cart-service/migrations/001_create_carts.up.sql

dev-cart:
	cd services/cart-service && go run ./cmd/main.go

test-cart:
	cd services/cart-service && go test ./... -v -race -count=1

build-cart:
	cd services/cart-service && go build -o bin/cart-service ./cmd/main.go

logs-cart:
	docker compose logs -f cart-service

# ── pricing-service ───────────────────────────────────────────────────────────
dev-pricing:
	cd services/pricing-service && go run ./cmd/main.go

test-pricing:
	cd services/pricing-service && go test ./... -v -race -count=1

build-pricing:
	cd services/pricing-service && go build -o bin/pricing-service ./cmd/main.go

logs-pricing:
	docker compose logs -f pricing-service

# ── order-service ─────────────────────────────────────────────────────────────
dev-order:
	cd services/order-service && go run ./cmd/main.go

test-order:
	cd services/order-service && go test ./... -v -race -count=1

build-order:
	cd services/order-service && go build -o bin/order-service ./cmd/main.go

logs-order:
	docker compose logs -f order-service

# ── order-service ─────────────────────────────────────────────────────────────
dev-order:
	cd services/order-service && go run ./cmd/main.go

test-order:
	cd services/order-service && go test ./... -v -race -count=1

build-order:
	cd services/order-service && go build -o bin/order-service ./cmd/main.go

logs-order:
	docker compose logs -f order-service

# ── payment-service ───────────────────────────────────────────────────────────
dev-payment:
	cd services/payment-service && go run ./cmd/main.go

test-payment:
	cd services/payment-service && go test ./... -v -race -count=1

build-payment:
	cd services/payment-service && go build -o bin/payment-service ./cmd/main.go

logs-payment:
	docker compose logs -f payment-service

# ── shipping-service ──────────────────────────────────────────────────────────
dev-shipping:
	cd services/shipping-service && go run ./cmd/main.go

test-shipping:
	cd services/shipping-service && go test ./... -v -race -count=1

build-shipping:
	cd services/shipping-service && go build -o bin/shipping-service ./cmd/main.go

logs-shipping:
	docker compose logs -f shipping-service

# ── size-service ──────────────────────────────────────────────────────────────
dev-size:
	cd services/size-service && go run ./cmd/main.go

build-size:
	cd services/size-service && go build -o bin/size-service ./cmd/main.go

# ── review-service ────────────────────────────────────────────────────────────
dev-review:
	cd services/review-service && go run ./cmd/main.go

build-review:
	cd services/review-service && go build -o bin/review-service ./cmd/main.go

# ── review-service ────────────────────────────────────────────────────────────
dev-review:
	cd services/review-service && go run ./cmd/main.go

build-review:
	cd services/review-service && go build -o bin/review-service ./cmd/main.go

# ── search-service ────────────────────────────────────────────────────────────
dev-search:
	cd services/search-service && go run ./cmd/main.go

build-search:
	cd services/search-service && go build -o bin/search-service ./cmd/main.go

# ── notification-service ──────────────────────────────────────────────────────
dev-notification:
	cd services/notification-service && go run ./cmd/main.go

build-notification:
	cd services/notification-service && go build -o bin/notification-service ./cmd/main.go

# ── loyalty-service ───────────────────────────────────────────────────────────
dev-loyalty:
	cd services/loyalty-service && go run ./cmd/main.go

build-loyalty:
	cd services/loyalty-service && go build -o bin/loyalty-service ./cmd/main.go

# ── loyalty-service ───────────────────────────────────────────────────────────
dev-loyalty:
	cd services/loyalty-service && go run ./cmd/main.go

build-loyalty:
	cd services/loyalty-service && go build -o bin/loyalty-service ./cmd/main.go

# ── recommendation-service ────────────────────────────────────────────────────
dev-recommendation:
	cd services/recommendation-service && go run ./cmd/main.go

build-recommendation:
	cd services/recommendation-service && go build -o bin/recommendation-service ./cmd/main.go

# ── cms-service ───────────────────────────────────────────────────────────────
dev-cms:
	cd services/cms-service && go run ./cmd/main.go

build-cms:
	cd services/cms-service && go build -o bin/cms-service ./cmd/main.go
