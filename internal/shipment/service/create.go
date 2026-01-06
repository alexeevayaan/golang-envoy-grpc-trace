package service

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/domain"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/dto"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
	"github.com/google/uuid"
)

func (s *Service) Create(ctx context.Context, input dto.CreateInput) (dto.CreateOutput, error) {
	ctx, span := tracer.Start(ctx, "service Create")
	defer span.End()

	var output dto.CreateOutput

	err := input.Validate()
	if err != nil {
		return output, fmt.Errorf("input.Validate: %w", err)
	}

	customer, err := s.grpcClient.GetByIdn(ctx, input.Customer.IDN)
	if err != nil || customer.GetId() == "" {
		customer, err = s.grpcClient.Create(ctx, input.Customer.IDN)
		if err != nil {
			return output, fmt.Errorf("s.grpcClient.Create: %w", err)
		}
	}

	customerID, _ := uuid.Parse(customer.GetId())

	shipmentNew := domain.Shipment{
		ID:         uuid.New(),
		Route:      input.Route,
		Price:      input.Price,
		CustomerID: customerID,
	}

	shipment, err := s.postgres.Create(ctx, shipmentNew)
	if err != nil {
		return output, fmt.Errorf("s.postgres.Create: %w", err)
	}

	return dto.CreateOutput{
		ID:         shipmentNew.ID.String(),
		Status:     shipment.Status,
		CustomerId: customer.GetId(),
	}, nil
}
