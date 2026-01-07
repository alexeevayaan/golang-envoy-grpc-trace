package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	Host string `default:"localhost" envconfig:"GRPC_CLIENT_HOST"`
	Port string `default:"50051"     envconfig:"GRPC_CLIENT_PORT"`
}

type Client struct {
	client customer.CustomerServiceClient
	conn   *grpc.ClientConn
}

func New(config Config) (*Client, error) {
	conn, err := grpc.NewClient(net.JoinHostPort(config.Host, config.Port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(timeoutInterceptor),
		grpc.WithUnaryInterceptor(optl.UnaryClientInterceptor("shipment-service")),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc.NewClient: %w", err)
	}

	client := customer.NewCustomerServiceClient(conn)

	return &Client{client, conn}, nil
}

func (c *Client) Close() {
	if err := c.conn.Close(); err != nil {
		slog.Error("s.client.Close: %w", err)
	}
}

func timeoutInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn,
	invoker grpc.UnaryInvoker, opts ...grpc.CallOption,
) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return invoker(ctx, method, req, reply, cc, opts...)
}
