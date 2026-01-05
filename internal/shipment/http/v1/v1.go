package v1

import "github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/service"

type Handler struct {
	service *service.Service
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		service: service,
	}
}
