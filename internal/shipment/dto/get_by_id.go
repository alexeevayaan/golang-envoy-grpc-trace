package dto

import "github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/domain"

type GetByIdOutput struct {
	domain.Shipment
}

type GetByIdInput struct {
	ID string
}
