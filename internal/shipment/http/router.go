package http

import (
	v1 "github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/http/v1"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/service"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl"
	"github.com/go-chi/chi/v5"
)

func ShipmentRouter(r *chi.Mux, s *service.Service) {
	ver1 := v1.NewHandler(s)

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Use(optl.MiddleWare)
			r.Post("/shipments", ver1.Create)
			r.Get("/shipments/{id}", ver1.GetByID)
		})
	})
}
