package grpc

import (
	"fmt"
	"log/slog"
	"net"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
	v1 "github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/repo/grpc/v1"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/service"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type Config struct {
	Port string `default:"50051" envconfig:"GRPC_PORT"`
}

type Server struct {
	server *grpc.Server
}

func New(c Config, service *service.Service) (*Server, error) {
	s := grpc.NewServer(
		grpc.Creds(insecure.NewCredentials()),
		grpc.ChainUnaryInterceptor(optl.UnaryServerInterceptor("shipment-service")),
	)

	reflection.Register(s)

	ver1 := v1.New(service)

	customer.RegisterCustomerServiceServer(s, ver1)

	err := start(s, c.Port)
	if err != nil {
		return nil, fmt.Errorf("start: %w", err)
	}

	return &Server{server: s}, nil
}

func start(server *grpc.Server, port string) error {
	conn, err := net.Listen("tcp", net.JoinHostPort("", port))
	if err != nil {
		return fmt.Errorf("net.Listen: %w", err)
	}

	go func() {
		if err = server.Serve(conn); err != nil {
			slog.Error("server.Serve: %v", err)
		}
	}()

	fmt.Println("grpc server: started on port: " + port)

	return nil
}

func (s *Server) Close() {
	s.server.GracefulStop()

	fmt.Println("grpc server: closed")
}
