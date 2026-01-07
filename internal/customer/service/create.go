package service

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
	"github.com/google/uuid"
)

func (s *Service) Create(ctx context.Context, idn string) (domain.Customer, error) {
	ctx, span := tracer.Start(ctx, "service Create")
	defer span.End()

	customer := domain.Customer{
		IDN: idn,
		ID:  uuid.New(),
	}
	c, err := s.postgres.Create(ctx, customer)
	if err != nil {
		return domain.Customer{}, fmt.Errorf("s.postgres.Create: %w", err)
	}

	return c, nil
}
