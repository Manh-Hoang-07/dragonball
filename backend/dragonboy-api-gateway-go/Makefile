.PHONY: build run tidy test vet fmt proto

build:
	go build -o bin/api-gateway ./cmd/api

run: build
	./bin/api-gateway

tidy:
	go mod tidy

test:
	go test ./... -count=1

vet:
	go vet ./...

fmt:
	gofmt -w .

# protoc-gen-go + protoc-gen-go-grpc phải có trong PATH.
# Go module: github.com/DANG-PH/api-gateway-go
proto:
	protoc -I proto --go_out=internal/protocol/pb --go_opt=paths=source_relative \
		--go-grpc_out=internal/protocol/pb --go-grpc_opt=paths=source_relative \
		proto/*.proto
