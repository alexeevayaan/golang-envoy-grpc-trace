package service

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

func (s *Service) GetByIDN(ctx context.Context, idn string) (domain.Customer, error) {
	ctx, span := tracer.Start(ctx, "service GetByIDN", trace.WithAttributes(
		attribute.String("idn", idn),
	))
	defer span.End()

	c, err := s.postgres.GetByIDN(ctx, idn)
	if err != nil {
		return domain.Customer{}, fmt.Errorf("s.postgres.GetByIDN: %w", err)
	}

	return c, nil
}
