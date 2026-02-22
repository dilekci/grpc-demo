# Build both services and generate protobuf
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache protobuf protobuf-dev
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

WORKDIR /app
COPY go.mod ./
RUN go mod tidy

COPY . .

RUN mkdir -p banking-server/pb payment-service/pb
RUN protoc --proto_path=banking-server/protobuf \
    --go_out=. --go_opt=module=dilekci/grpc/go \
    --go-grpc_out=. --go-grpc_opt=module=dilekci/grpc/go \
    banking-server/protobuf/banking.proto
RUN protoc --proto_path=payment-service/protobuf \
    --go_out=. --go_opt=module=dilekci/grpc/go \
    --go-grpc_out=. --go-grpc_opt=module=dilekci/grpc/go \
    payment-service/protobuf/banking.proto \
    payment-service/protobuf/payment.proto

RUN go build -o /out/banking-server ./banking-server
RUN go build -o /out/payment-service ./payment-service

FROM alpine:latest AS banking
WORKDIR /app
COPY --from=builder /out/banking-server .
COPY --from=builder /app/banking-server/pb /app/pb
CMD ["./banking-server"]

FROM alpine:latest AS payment
WORKDIR /app
COPY --from=builder /out/payment-service .
COPY --from=builder /app/payment-service/pb /app/pb
CMD ["./payment-service"]
