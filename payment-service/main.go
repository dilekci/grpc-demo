package main

import (
	"context"
	"log"
	"net"
	"os"
	"time"

	"dilekci/grpc/go/payment-service/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const listenAddr = ":50052"

type paymentServer struct {
	pb.UnimplementedPaymentServiceServer
	banking pb.BankingServiceClient
}

func (s *paymentServer) CreatePayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	return s.banking.ProcessPayment(ctx, req)
}

func main() {
	bankingAddr := os.Getenv("BANKING_ADDR")
	if bankingAddr == "" {
		bankingAddr = "banking-server:50051"
	}

	conn, err := grpc.Dial(bankingAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to banking-server at %s: %v", bankingAddr, err)
	}
	defer conn.Close()

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", listenAddr, err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterPaymentServiceServer(grpcServer, &paymentServer{
		banking: pb.NewBankingServiceClient(conn),
	})

	log.Printf("payment-service listening on %s", listenAddr)
	log.Printf("connected to banking-server at %s", bankingAddr)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("grpc server failed: %v", err)
	}
}
