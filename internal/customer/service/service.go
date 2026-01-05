package service

import (
	"context"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
)

type Postgres interface {
	Create(ctx context.Context, c domain.Customer) (domain.Customer, error)
	GetByIDN(ctx context.Context, idn string) (domain.Customer, error)
}

type Service struct {
	postgres Postgres
}

func New(postgres Postgres) *Service {
	return &Service{
		postgres: postgres,
	}
}
