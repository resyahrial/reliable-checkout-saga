package service

import (
	"context"
	"fmt"
	"time"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga/domain"
)

type Repository interface {
	Ping(context.Context) error
	SaveSaga(context.Context, SagaRecord) error
	SaveTransition(context.Context, TransitionRecord) error
	SaveStep(context.Context, StepRecord) error
}

type Service struct {
	repository Repository
	now        func() time.Time
}

type SagaRecord struct {
	ID           string
	OrderID      string
	Status       string
	CurrentState domain.State
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type TransitionRecord struct {
	SagaID    string
	FromState domain.State
	ToState   domain.State
	Reason    string
	CreatedAt time.Time
}

type StepRecord struct {
	SagaID       string
	StepName     string
	Status       string
	StartedAt    time.Time
	CompletedAt  *time.Time
	ErrorMessage *string
}

func New(repository Repository, now ...func() time.Time) Service {
	clock := time.Now
	if len(now) != 0 && now[0] != nil {
		clock = now[0]
	}

	return Service{repository: repository, now: clock}
}

func (s Service) Ready(ctx context.Context) error {
	if s.repository == nil {
		return fmt.Errorf("repository is required")
	}

	return s.repository.Ping(ctx)
}

func (s Service) Start(ctx context.Context, sagaID string, orderID string) (SagaRecord, error) {
	if s.repository == nil {
		return SagaRecord{}, fmt.Errorf("repository is required")
	}

	now := s.now()
	record := SagaRecord{
		ID:           sagaID,
		OrderID:      orderID,
		Status:       domain.SagaStatusInProgress,
		CurrentState: domain.StateStarted,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repository.SaveSaga(ctx, record); err != nil {
		return SagaRecord{}, err
	}

	if err := s.repository.SaveStep(ctx, StepRecord{
		SagaID:      sagaID,
		StepName:    domain.StepNameForState(domain.StateStarted),
		Status:      domain.SagaStepStatusCompleted,
		StartedAt:   now,
		CompletedAt: &now,
	}); err != nil {
		return SagaRecord{}, err
	}

	return record, nil
}

func (s Service) Transition(ctx context.Context, sagaID string, from domain.State, to domain.State, reason string) (SagaRecord, error) {
	if s.repository == nil {
		return SagaRecord{}, fmt.Errorf("repository is required")
	}

	if !from.Valid() {
		return SagaRecord{}, fmt.Errorf("unsupported from state %q", from)
	}

	if err := from.CanTransitionTo(to); err != nil {
		return SagaRecord{}, err
	}

	now := s.now()
	if err := s.repository.SaveTransition(ctx, TransitionRecord{
		SagaID:    sagaID,
		FromState: from,
		ToState:   to,
		Reason:    reason,
		CreatedAt: now,
	}); err != nil {
		return SagaRecord{}, err
	}

	completedAt := now
	if err := s.repository.SaveStep(ctx, StepRecord{
		SagaID:      sagaID,
		StepName:    domain.StepNameForState(from),
		Status:      domain.SagaStepStatusCompleted,
		StartedAt:   now,
		CompletedAt: &completedAt,
	}); err != nil {
		return SagaRecord{}, err
	}

	nextStepStatus := domain.SagaStepStatusInProgress
	var nextStepCompletedAt *time.Time
	if to == domain.StateCompleted {
		nextStepStatus = domain.SagaStepStatusCompleted
		nextStepCompletedAt = &completedAt
	}

	if err := s.repository.SaveStep(ctx, StepRecord{
		SagaID:      sagaID,
		StepName:    domain.StepNameForState(to),
		Status:      nextStepStatus,
		StartedAt:   now,
		CompletedAt: nextStepCompletedAt,
	}); err != nil {
		return SagaRecord{}, err
	}

	record := SagaRecord{
		ID:           sagaID,
		Status:       domain.SagaStatusInProgress,
		CurrentState: to,
		UpdatedAt:    now,
	}
	if to == domain.StateCompleted {
		record.Status = string(domain.StateCompleted)
	}

	if err := s.repository.SaveSaga(ctx, record); err != nil {
		return SagaRecord{}, err
	}

	return record, nil
}
