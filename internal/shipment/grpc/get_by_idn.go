package grpc

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
)

func (c *Client) GetByIdn(ctx context.Context, idn string) (customer.CustomerResponse, error) {
	ctx, span := tracer.Start(ctx, "grpc_client GetByIdn")
	defer span.End()

	input := customer.GetCustomerRequest{Idn: idn}

	resp, err := c.client.GetCustomer(ctx, &input)
	if err != nil {
		return customer.CustomerResponse{}, fmt.Errorf("c.client.UpsertCustomer: %w", err)
	}

	return *resp, nil
}
