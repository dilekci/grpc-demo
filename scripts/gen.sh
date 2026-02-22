#!/bin/sh
set -euo pipefail

docker run --rm \
  -v "$PWD:/app" -w /app \
  golang:1.23-alpine sh -c \
  "apk add --no-cache protobuf protobuf-dev && \
   go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11 && \
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1 && \
   mkdir -p banking-server/pb payment-service/pb && \
   protoc --proto_path=banking-server/protobuf \
     --go_out=. --go_opt=module=dilekci/grpc/go \
     --go-grpc_out=. --go-grpc_opt=module=dilekci/grpc/go \
     banking-server/protobuf/banking.proto && \
   protoc --proto_path=payment-service/protobuf \
     --go_out=. --go_opt=module=dilekci/grpc/go \
     --go-grpc_out=. --go-grpc_opt=module=dilekci/grpc/go \
     payment-service/protobuf/banking.proto \
     payment-service/protobuf/payment.proto"
