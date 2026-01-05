package postgres

import (
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/postgres"
)

type Postgres struct {
	pool *postgres.Pool
}

func New(pool *postgres.Pool) *Postgres {
	return &Postgres{
		pool: pool,
	}
}
