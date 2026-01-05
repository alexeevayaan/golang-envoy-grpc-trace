package service

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/dto"
	"github.com/google/uuid"
)

func (s *Service) GetById(ctx context.Context, input dto.GetByIdInput) (dto.GetByIdOutput, error) {
	var output dto.GetByIdOutput

	id, err := uuid.Parse(input.ID)
	if err != nil {
		return output, fmt.Errorf("uuid.Parse: %w", err)
	}

	shipment, err := s.postgres.GetById(ctx, id)
	if err != nil {
		return output, fmt.Errorf("s.postgres.GetById: %w", err)
	}

	return dto.GetByIdOutput{Shipment: shipment}, nil
}
