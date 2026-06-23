package repository

import "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"

type PostgresStore struct {
	database *database.Connection
}

func NewPostgres(connection *database.Connection) PostgresStore {
	return PostgresStore{database: connection}
}
