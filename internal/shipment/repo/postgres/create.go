package postgres

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/domain"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (p *Postgres) Create(ctx context.Context, s domain.Shipment) (domain.Shipment, error) {
	ctx, span := tracer.Start(ctx, "repo postgres Create")
	defer span.End()

	const sql = `INSERT INTO shipments (id, route, price, customer_id) VALUES ($1, $2, $3, $4) RETURNING route, price, status, customer_id, created_at`

	args := []any{
		s.ID,
		s.Route,
		s.Price,
		s.CustomerID,
	}

	dto := struct {
		Route      pgtype.Text
		Price      pgtype.Int4
		Status     pgtype.Text
		CustomerID pgtype.UUID
		CreatedAt  pgtype.Timestamp
	}{}

	dest := []any{
		&dto.Route,
		&dto.Price,
		&dto.Status,
		&dto.CustomerID,
		&dto.CreatedAt,
	}

	err := p.pool.QueryRow(ctx, sql, args...).Scan(dest...)
	if err != nil {
		return domain.Shipment{}, fmt.Errorf("p.pool.QueryRow: %w", err)
	}

	return domain.Shipment{
		ID:         s.ID,
		Route:      dto.Route.String,
		Price:      int(dto.Price.Int32),
		Status:     dto.Status.String,
		CustomerID: uuid.MustParse(dto.CustomerID.String()),
		CreatedAt:  dto.CreatedAt.Time,
	}, nil
}
