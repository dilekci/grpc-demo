# Go Protobuf Demo (Docker-Friendly)

This project defines payment-related gRPC services in Go and runs them as a minimal microservices setup:
- `banking-server` (authorizes payments)
- `payment-service` (receives payment requests and calls `banking-server`)

**What it does**
1. `payment-service` accepts a `PaymentRequest`.
2. It calls `banking-server` via gRPC.
3. `banking-server` returns a `PaymentResponse`.

## Requirements
- Docker (for the recommended workflow)
- Go (optional, for local builds)

## Run With Docker Compose (Recommended)
1. Generate protobufs locally (optional but useful for IDEs):
```sh
go generate ./...
```

2. Build and start both services:
```sh
docker compose up --build
```

The services listen on:
- `banking-server`: `localhost:50051`
- `payment-service`: `localhost:50052`

## Test With grpcurl (Recommended)
This will call `payment-service`, which in turn calls `banking-server`.

```sh
docker run --rm --network go_default \
  -v "$PWD/payment-service/protobuf:/protos" \
  -v "$PWD/banking-server/protobuf:/banking" \
  fullstorydev/grpcurl \
  -plaintext \
  -import-path /protos \
  -import-path /banking \
  -proto /protos/payment.proto \
  -d '{"customerId":"user_987","amount":250.75,"currency":"TRY","method":"CREDIT_CARD"}' \
  payment-service:50052 payment.PaymentService/CreatePayment
```

Expected response:
```json
{
  "transactionId": "tx_user_987_25075",
  "success": true,
  "message": "approved"
}
```

Try a declined payment:
```sh
docker run --rm --network go_default \
  -v "$PWD/payment-service/protobuf:/protos" \
  -v "$PWD/banking-server/protobuf:/banking" \
  fullstorydev/grpcurl \
  -plaintext \
  -import-path /protos \
  -import-path /banking \
  -proto /protos/payment.proto \
  -d '{"customerId":"user_987","amount":1500,"currency":"TRY","method":"CREDIT_CARD"}' \
  payment-service:50052 payment.PaymentService/CreatePayment
```

## Local Build (Optional)
If you want `go build` to work locally, you must generate the `pb` packages first. The project includes a Docker-based generator:

```sh
go generate ./...
go build
```

`go generate` runs `scripts/gen.sh`, which uses a Dockerized Go + Protobuf toolchain to produce the `pb` packages on your machine.

## Project Structure
- `banking-server/protobuf/` - Banking gRPC schema
- `banking-server/pb/` - Banking generated Go files
- `banking-server/main.go` - gRPC banking service
- `payment-service/protobuf/` - Payment gRPC schema (includes a local copy of banking proto)
- `payment-service/pb/` - Payment generated Go files
- `payment-service/main.go` - gRPC payment service
- `scripts/gen.sh` - Docker-based generator
- `Dockerfile.services` - Build + runtime images for services
- `docker-compose.yml` - Local microservices setup

## Notes
- If you're only using Docker Compose, you don't need `pb/` on your host at all.
# grpc-demo
