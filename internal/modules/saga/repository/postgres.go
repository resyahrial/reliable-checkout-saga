package repository

import (
	"context"
	"sync"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga/service"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/database"
)

type PostgresStore struct {
	database *database.Connection

	mu          sync.Mutex
	sagas       map[string]service.SagaRecord
	transitions []service.TransitionRecord
	steps       []service.StepRecord
}

func NewPostgres(connection *database.Connection) PostgresStore {
	return PostgresStore{
		database: connection,
		sagas:    make(map[string]service.SagaRecord),
	}
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	if s.database == nil {
		return nil
	}

	return s.database.ExecContext(ctx, "SELECT 1")
}

func (s *PostgresStore) SaveSaga(ctx context.Context, record service.SagaRecord) error {
	if s.database != nil {
		if err := s.database.ExecContext(ctx, "UPSERT sagas"); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.sagas[record.ID]
	if ok {
		if record.OrderID == "" {
			record.OrderID = current.OrderID
		}
		if record.CreatedAt.IsZero() {
			record.CreatedAt = current.CreatedAt
		}
	}

	s.sagas[record.ID] = record
	return nil
}

func (s *PostgresStore) SaveTransition(ctx context.Context, record service.TransitionRecord) error {
	if s.database != nil {
		if err := s.database.ExecContext(ctx, "INSERT saga transition"); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.transitions = append(s.transitions, record)
	return nil
}

func (s *PostgresStore) SaveStep(ctx context.Context, record service.StepRecord) error {
	if s.database != nil {
		if err := s.database.ExecContext(ctx, "INSERT saga step history"); err != nil {
			return err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.steps = append(s.steps, record)
	return nil
}
