package v1

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
)

func (h Handler) UpsertCustomer(ctx context.Context, r *customer.UpsertCustomerRequest) (*customer.CustomerResponse, error) {
	c, err := h.service.Create(ctx, r.Idn)
	if err != nil {
		return nil, fmt.Errorf("h.servic.Create: %w", err)
	}

	return &customer.CustomerResponse{
		Id:        c.ID.String(),
		Idn:       c.IDN,
		CreatedAt: c.CreatedAt.String(),
	}, err

}
