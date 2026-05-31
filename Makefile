.PHONY: all build build-backend build-frontend run run-mock clean generate ebpf test lint docker-up docker-down docker-rebuild

BINARY_NAME := network-monitor
OUTPUT_DIR := bin

all: generate build

generate:
	@echo "Generating eBPF Go bindings..."
	cd backend && go generate ./internal/ebpf/...

ebpf:
	@echo "Compiling eBPF program..."
	cd ebpf && clang -target bpf -D__TARGET_ARCH_x86_64 \
		-I /usr/include/x86_64-linux-gnu \
		-O2 -g -o network_monitor.bpf.o network_monitor.bpf.c

build-backend: generate
	@echo "Building Go backend..."
	cd backend && CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
		go build -o ../$(OUTPUT_DIR)/$(BINARY_NAME) ./cmd/server

build-frontend:
	@echo "Building Vue3 frontend..."
	cd frontend && npm run build

build: build-backend build-frontend

run:
	@echo "Running with eBPF (requires root and Linux)..."
	cd backend && sudo go run ./cmd/server

run-mock:
	@echo "Running in mock mode..."
	cd backend && go run ./cmd/server --mock

dev-frontend:
	@echo "Starting frontend dev server..."
	cd frontend && npm run dev

lint:
	@echo "Running Go linter..."
	cd backend && go vet ./...
	@echo "Running frontend linter..."
	cd frontend && npm run lint

test:
	@echo "Running tests..."
	cd backend && go test -v ./...

docker-up:
	@echo "Starting all services with Docker Compose..."
	docker-compose up -d

docker-down:
	@echo "Stopping all services..."
	docker-compose down

docker-rebuild:
	@echo "Rebuilding and restarting all services..."
	docker-compose down
	docker-compose up -d --build

clean:
	@echo "Cleaning..."
	rm -rf $(OUTPUT_DIR)
	rm -f ebpf/*.o
	cd backend && go clean
	cd frontend && rm -rf dist node_modules

help:
	@echo "Available targets:"
	@echo "  make generate       - Generate eBPF Go bindings"
	@echo "  make ebpf           - Compile eBPF C program"
	@echo "  make build-backend  - Build Go backend"
	@echo "  make build-frontend - Build Vue3 frontend"
	@echo "  make build          - Build all"
	@echo "  make run            - Run with eBPF (requires Linux + root)"
	@echo "  make run-mock       - Run in mock mode (demo)"
	@echo "  make dev-frontend   - Start frontend dev server"
	@echo "  make lint           - Run linters"
	@echo "  make test           - Run tests"
	@echo "  make docker-up      - Start services with Docker Compose"
	@echo "  make docker-down    - Stop services"
	@echo "  make docker-rebuild - Rebuild and restart services"
	@echo "  make clean          - Clean build artifacts"
