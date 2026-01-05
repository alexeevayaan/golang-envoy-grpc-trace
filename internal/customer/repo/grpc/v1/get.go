package v1

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
)

func (h Handler) GetCustomer(ctx context.Context, r *customer.GetCustomerRequest) (*customer.CustomerResponse, error) {
	c, err := h.service.GetByIDN(ctx, r.Idn)
	fmt.Println("abac", r.Idn, err)
	if err != nil {
		return nil, fmt.Errorf("h.servic.GetByIDN: %w", err)
	}

	return &customer.CustomerResponse{
		Id:        c.ID.String(),
		Idn:       c.IDN,
		CreatedAt: c.CreatedAt.String(),
	}, err

}
