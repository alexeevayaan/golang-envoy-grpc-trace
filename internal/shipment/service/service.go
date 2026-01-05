package service

import (
	"context"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/domain"
	"github.com/google/uuid"
)

type GrpcClient interface {
	Create(ctx context.Context, idn string) (customer.CustomerResponse, error)
	GetByIdn(ctx context.Context, idn string) (customer.CustomerResponse, error)
}

type Postgres interface {
	Create(ctx context.Context, s domain.Shipment) (domain.Shipment, error)
	GetById(ctx context.Context, id uuid.UUID) (domain.Shipment, error)
}

type Service struct {
	postgres   Postgres
	grpcClient GrpcClient
}

func New(postgres Postgres, grpcClient GrpcClient) *Service {
	return &Service{
		postgres:   postgres,
		grpcClient: grpcClient,
	}
}
