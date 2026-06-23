package repository

import (
	"context"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

type PostgresStore struct {
	database *database.Connection
}

func NewPostgres(connection *database.Connection) PostgresStore {
	return PostgresStore{database: connection}
}

func (s PostgresStore) Ping(ctx context.Context) error {
	return s.database.ExecContext(ctx, "SELECT 1")
}
