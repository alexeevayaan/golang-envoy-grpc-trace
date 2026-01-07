package postgres

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
)

func (p *Postgres) Create(ctx context.Context, c domain.Customer) (domain.Customer, error) {
	ctx, span := tracer.Start(ctx, "repo postgres Create")
	defer span.End()

	const sql = `INSERT INTO customers (id, idn) VALUES ($1, $2) RETURNING id, idn, created_at`

	args := []any{c.ID, c.IDN}

	err := p.pool.QueryRow(ctx, sql, args...).Scan(&c.ID, &c.IDN, &c.CreatedAt)
	if err != nil {
		return domain.Customer{}, fmt.Errorf("p.pool.QueryRow: %w", err)
	}

	return c, nil
}
