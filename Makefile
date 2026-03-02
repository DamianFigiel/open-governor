.PHONY: all build test clean run-proxy run-api run-registry run-audit run-finops dev lint proto

GO_SERVICES := proxy api registry audit
FINOPS_DIR := finops
DASHBOARD_DIR := dashboard

all: build

build:
	@for svc in $(GO_SERVICES); do \
		echo "Building $$svc..."; \
		go build -o bin/$$svc ./cmd/$$svc; \
	done

test:
	go test ./... -v -count=1
	cd $(FINOPS_DIR) && python -m pytest tests/ -v
	cd $(DASHBOARD_DIR) && npm test -- --run

test-go:
	go test ./... -v -count=1

test-finops:
	cd $(FINOPS_DIR) && python -m pytest tests/ -v

test-dashboard:
	cd $(DASHBOARD_DIR) && npm test -- --run

test-policies:
	opa test policies/ -v

clean:
	rm -rf bin/
	find . -name '__pycache__' -type d -exec rm -rf {} + 2>/dev/null || true

run-proxy:
	go run ./cmd/proxy

run-api:
	go run ./cmd/api

run-registry:
	go run ./cmd/registry

run-audit:
	go run ./cmd/audit

run-finops:
	cd $(FINOPS_DIR) && uvicorn main:app --host 0.0.0.0 --port 8084 --reload

dev:
	docker compose -f deploy/docker-compose.yaml build
	docker compose -f deploy/docker-compose.yaml up -d

dev-down:
	docker compose -f deploy/docker-compose.yaml down -v

dev-restart:
	docker compose -f deploy/docker-compose.yaml down
	docker compose -f deploy/docker-compose.yaml build
	docker compose -f deploy/docker-compose.yaml up -d

dev-clean:
	docker compose -f deploy/docker-compose.yaml down -v --rmi local

lint:
	golangci-lint run ./...
	cd $(FINOPS_DIR) && ruff check .
	cd $(DASHBOARD_DIR) && npm run lint

proto:
	@for p in proxy registry audit finops; do \
		protoc --go_out=. --go-grpc_out=. proto/$$p.proto; \
	done

migrate-up:
	@for f in migrations/postgres/*.up.sql; do \
		echo "Applying $$f..."; \
		psql "$$DATABASE_URL" -f "$$f"; \
	done

migrate-clickhouse:
	@for f in migrations/clickhouse/*.sql; do \
		echo "Applying $$f..."; \
		clickhouse-client --query "$$(cat $$f)"; \
	done
