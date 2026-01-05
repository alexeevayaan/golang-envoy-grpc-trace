package grpc

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
)

func (c *Client) GetByIdn(ctx context.Context, idn string) (customer.CustomerResponse, error) {
	input := customer.GetCustomerRequest{Idn: idn}

	resp, err := c.client.GetCustomer(ctx, &input)
	if err != nil {
		return customer.CustomerResponse{}, fmt.Errorf("c.client.UpsertCustomer: %w", err)
	}

	return *resp, nil
}
