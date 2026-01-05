package grpc

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/gen/grpc/customer"
)

func (c *Client) Create(ctx context.Context, idn string) (customer.CustomerResponse, error) {
	input := customer.UpsertCustomerRequest{Idn: idn}

	resp, err := c.client.UpsertCustomer(ctx, &input)
	if err != nil {
		return customer.CustomerResponse{}, fmt.Errorf("c.client.UpsertCustomer: %w", err)
	}

	return *resp, nil
}
