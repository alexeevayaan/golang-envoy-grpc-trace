package config

import (
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/grpc"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/httpserver"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/postgres"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"

	grpcServer "github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/grpc"
)

type AppCustomer struct {
	Name    string `envconfig:"APP_CUSTOMER_NAME"    required:"true"`
	Version string `envconfig:"APP_CUSTOMER_VERSION" required:"true"`
}

type AppShipment struct {
	Name       string `envconfig:"APP_SHIPMENT_NAME"    required:"true"`
	Version    string `envconfig:"APP_SHIPMENT_VERSION" required:"true"`
	HttpServer httpserver.Config
	OTEL       optl.Config
}

type Config struct {
	AppCustomer AppCustomer
	AppShipment AppShipment
	Postgres    postgres.Config
	GrpcClient  grpc.Config
	GrpcServer  grpcServer.Config
}

func New() (Config, error) {
	var config Config

	err := godotenv.Load(".env.example")
	if err != nil {
		return config, fmt.Errorf("godotenv.Load: %w", err)
	}

	err = envconfig.Process("customer", &config)
	if err != nil {
		return config, fmt.Errorf("envconfig.Process: %w", err)
	}

	return config, nil
}
