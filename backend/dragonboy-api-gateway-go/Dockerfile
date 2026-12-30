FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api-gateway ./cmd/api

FROM alpine:3.21
RUN adduser -D -u 10001 gateway
WORKDIR /app
COPY --from=builder /out/api-gateway /app/api-gateway
USER gateway
EXPOSE 3000
CMD ["/app/api-gateway"]
