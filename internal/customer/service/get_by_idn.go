package service

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
)

func (s *Service) GetByIDN(ctx context.Context, idn string) (domain.Customer, error) {
	c, err := s.postgres.GetByIDN(ctx, idn)
	if err != nil {
		return domain.Customer{}, fmt.Errorf("s.postgres.GetByIDN: %w", err)
	}

	return c, nil
}
