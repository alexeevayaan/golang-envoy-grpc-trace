package postgres

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (p *Postgres) GetByIDN(ctx context.Context, id string) (domain.Customer, error) {
	const sql = `SELECT id, idn, created_at FROM customers WHERE idn = $1`

	dto := struct {
		ID        pgtype.UUID
		IDN       pgtype.Text
		CreatedAt pgtype.Timestamp
	}{}

	dest := []any{
		&dto.ID,
		&dto.IDN,
		&dto.CreatedAt,
	}

	err := p.pool.QueryRow(ctx, sql, id).Scan(dest...)
	if err != nil {
		return domain.Customer{}, fmt.Errorf("p.pool.QueryRow: %w", err)
	}

	cID, _ := uuid.FromBytes(dto.ID.Bytes[:])

	return domain.Customer{
		ID:        cID,
		IDN:       dto.IDN.String,
		CreatedAt: dto.CreatedAt.Time,
	}, nil

}
