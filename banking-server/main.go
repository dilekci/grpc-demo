package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"dilekci/grpc/go/banking-server/pb"

	"google.golang.org/grpc"
)

const listenAddr = ":50051"

type bankingServer struct {
	pb.UnimplementedBankingServiceServer
}

func (s *bankingServer) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	_ = ctx

	if req.GetAmount() <= 0 {
		return &pb.PaymentResponse{
			TransactionId: "tx_invalid",
			Success:       false,
			Message:       "amount must be greater than 0",
		}, nil
	}

	// Simple demo rule: approve payments up to 1000
	if req.GetAmount() > 1000 {
		return &pb.PaymentResponse{
			TransactionId: "tx_denied",
			Success:       false,
			Message:       "insufficient funds",
		}, nil
	}

	return &pb.PaymentResponse{
		TransactionId: fmt.Sprintf("tx_%s_%d", req.GetCustomerId(), int64(req.GetAmount()*100)),
		Success:       true,
		Message:       "approved",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", listenAddr, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterBankingServiceServer(grpcServer, &bankingServer{})

	log.Printf("banking-server listening on %s", listenAddr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("grpc server failed: %v", err)
	}
}
