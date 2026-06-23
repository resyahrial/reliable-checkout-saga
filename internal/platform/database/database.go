package database

import (
	"context"
	"fmt"
	"sort"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

const DriverPostgres = "postgres"

type Connection struct {
	Driver string
	DSN    string
	Closed bool

	transactions int
}

type Executor interface {
	ExecContext(context.Context, string, ...any) error
}

type Transactor interface {
	BeginTx(context.Context) (*Tx, error)
}

type Tx struct {
	connection *Connection
	closed     bool
	committed  bool
	rolledBack bool
}

type Migration struct {
	Module string
	Name   string
	UpSQL  string
}

type MigrationSet struct {
	migrations []Migration
}

func New(cfg config.Config) (Connection, error) {
	if cfg.DatabaseURL == "" {
		return Connection{}, fmt.Errorf("database URL is required")
	}

	return Connection{
		Driver: DriverPostgres,
		DSN:    cfg.DatabaseURL,
	}, nil
}

func (c *Connection) Close() error {
	c.Closed = true
	return nil
}

func (c *Connection) ExecContext(_ context.Context, _ string, _ ...any) error {
	if c.Closed {
		return fmt.Errorf("database connection is closed")
	}

	return nil
}

func (c *Connection) BeginTx(_ context.Context) (*Tx, error) {
	if c.Closed {
		return nil, fmt.Errorf("database connection is closed")
	}

	c.transactions++

	return &Tx{connection: c}, nil
}

func (tx *Tx) ExecContext(_ context.Context, _ string, _ ...any) error {
	if tx.closed {
		return fmt.Errorf("transaction is closed")
	}

	return nil
}

func (tx *Tx) Commit() error {
	if tx.closed {
		return fmt.Errorf("transaction is closed")
	}

	tx.closed = true
	tx.committed = true
	return nil
}

func (tx *Tx) Rollback() error {
	if tx.closed {
		return fmt.Errorf("transaction is closed")
	}

	tx.closed = true
	tx.rolledBack = true
	return nil
}

func NewMigrationSet() *MigrationSet {
	return &MigrationSet{}
}

func (s *MigrationSet) Register(migrations ...Migration) {
	s.migrations = append(s.migrations, migrations...)
}

func (s *MigrationSet) Migrations() []Migration {
	migrations := append([]Migration(nil), s.migrations...)
	sort.Slice(migrations, func(i, j int) bool {
		if migrations[i].Module == migrations[j].Module {
			return migrations[i].Name < migrations[j].Name
		}

		return migrations[i].Module < migrations[j].Module
	})

	return migrations
}
