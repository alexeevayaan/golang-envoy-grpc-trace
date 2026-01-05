package v1

import (
	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/service"
)

type Handler struct {
	customer.UnimplementedCustomerServiceServer
	service *service.Service
}

func New(s *service.Service) *Handler {
	return &Handler{
		service: s,
	}
}
