package service

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
	"github.com/google/uuid"
)

func (s *Service) Create(ctx context.Context, idn string) (domain.Customer, error) {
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
