# â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•
# game-service-go â€” Makefile
# DÃ¹ng: make <command>
# â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•â•

.PHONY: run dev build test test/cover lint fmt vet tidy clean docker/build docker/run help

help:
	@echo ""
	@echo "  Commands:"
	@echo ""
	@echo "  make dev          Cháº¡y server vá»›i hot-reload (Air) â† dÃ¹ng hÃ ng ngÃ y"
	@echo "  make run          Cháº¡y server (go run, fallback)"
	@echo "  make build        Compile binary â†’ bin/api"
	@echo "  make test         Cháº¡y tests vá»›i race detector"
	@echo "  make test/cover   Cháº¡y tests + xuáº¥t coverage.html"
	@echo "  make lint         Cháº¡y golangci-lint"
	@echo "  make fmt          Format code (go fmt)"
	@echo "  make vet          Static check (go vet)"
	@echo "  make tidy         Dá»n go.mod vÃ  go.sum"
	@echo "  make clean        XÃ³a bin/, coverage, tmp/"
	@echo "  make docker/build Build Docker image"
	@echo "  make docker/run   Cháº¡y container vá»›i .env"
	@echo ""

# â”€â”€ Development â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€
dev:
	air

# Fallback náº¿u khÃ´ng dÃ¹ng Air
run:
	go run cmd/api/main.go

# Compile ra binary tÄ©nh vÃ o bin/api
build:
	go build -ldflags="-s -w" -o bin/api cmd/api/main.go

# â”€â”€ Testing â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

test:
	go test ./... -race -cover

test/cover:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# â”€â”€ Code Quality â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

lint:
	golangci-lint run ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

# â”€â”€ Cleanup â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

clean:
	rm -rf bin/ coverage.out coverage.html tmp/

# â”€â”€ Docker â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€â”€

docker/build:
	docker build -t auth-service-go .

docker/run:
	docker run --env-file .env -p 3001:3001 -p 50051:50051 auth-service-go

proto-win:
	if not exist internal\protocol\pb mkdir internal\protocol\pb
	if not exist internal\protocol\pb\pay mkdir internal\protocol\pb\pay
	if not exist internal\protocol\pb\user mkdir internal\protocol\pb\user
	protoc --proto_path=proto --go_out=internal/protocol/pb --go_opt=paths=source_relative --go-grpc_out=internal/protocol/pb --go-grpc_opt=paths=source_relative proto/auth.proto
	protoc --proto_path=proto --go_out=internal/protocol/pb/pay --go_opt=paths=source_relative --go-grpc_out=internal/protocol/pb/pay --go-grpc_opt=paths=source_relative proto/pay.proto
	protoc --proto_path=proto --go_out=internal/protocol/pb/user --go_opt=paths=source_relative --go-grpc_out=internal/protocol/pb/user --go-grpc_opt=paths=source_relative proto/user.proto
	@echo "Generated: internal/protocol/pb/auth*.pb.go + pb/pay/* + pb/user/*"