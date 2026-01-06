package postgres

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/domain"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (p *Postgres) GetById(ctx context.Context, id uuid.UUID) (domain.Shipment, error) {
	ctx, span := tracer.Start(ctx, "repo postgres GetById")
	defer span.End()

	const sql = `SELECT route, price, status, customer_id, created_at FROM shipments WHERE id = $1`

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
	err := p.pool.QueryRow(ctx, sql, id).Scan(dest...)
	if err != nil {
		return domain.Shipment{}, fmt.Errorf("p.pool.QueryRow: %w", err)
	}

	cID, _ := uuid.FromBytes(dto.CustomerID.Bytes[:])

	return domain.Shipment{
		ID:         id,
		Route:      dto.Route.String,
		Price:      int(dto.Price.Int32),
		Status:     dto.Status.String,
		CustomerID: cID,
		CreatedAt:  dto.CreatedAt.Time,
	}, nil
}
