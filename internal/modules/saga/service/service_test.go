package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga/domain"
)

func TestServiceReadyRequiresRepository(t *testing.T) {
	t.Parallel()

	err := New(nil, nil).Ready(context.Background())
	if err == nil {
		t.Fatal("Ready() error = nil, want error")
	}
}

func TestServiceReadyReturnsRepositoryStatus(t *testing.T) {
	t.Parallel()

	repository := &readyRepository{}

	err := New(repository).Ready(context.Background())
	if err != nil {
		t.Fatalf("Ready() error = %v", err)
	}
}

func TestServiceReadyReturnsRepositoryError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("storage unavailable")
	repository := &readyRepository{pingErr: wantErr}

	err := New(repository).Ready(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Ready() error = %v, want %v", err, wantErr)
	}
}

func TestServiceStartPersistsSagaAndInitialStep(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.June, 23, 10, 0, 0, 0, time.UTC)
	repository := &recordingRepository{}

	service := New(repository, func() time.Time { return now })
	record, err := service.Start(context.Background(), "saga-1", "order-1")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	if record.ID != "saga-1" || record.OrderID != "order-1" {
		t.Fatalf("Start() record = %+v", record)
	}

	if record.Status != domain.SagaStatusInProgress {
		t.Fatalf("status = %q, want %q", record.Status, domain.SagaStatusInProgress)
	}

	if record.CurrentState != domain.StateStarted {
		t.Fatalf("current state = %q, want %q", record.CurrentState, domain.StateStarted)
	}

	if len(repository.sagas) != 1 {
		t.Fatalf("saga writes = %d, want 1", len(repository.sagas))
	}

	if len(repository.steps) != 1 {
		t.Fatalf("step writes = %d, want 1", len(repository.steps))
	}

	if repository.steps[0].StepName != "StartSaga" {
		t.Fatalf("step name = %q, want %q", repository.steps[0].StepName, "StartSaga")
	}

	if repository.steps[0].Status != domain.SagaStepStatusCompleted {
		t.Fatalf("step status = %q, want %q", repository.steps[0].Status, domain.SagaStepStatusCompleted)
	}
}

func TestServiceTransitionPersistsSagaTransitionAndSteps(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.June, 23, 10, 0, 0, 0, time.UTC)
	repository := &recordingRepository{}
	service := New(repository, func() time.Time { return now })

	if _, err := service.Start(context.Background(), "saga-1", "order-1"); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	record, err := service.Transition(context.Background(), "saga-1", domain.StateStarted, domain.StateReservingInventory, "inventory reservation started")
	if err != nil {
		t.Fatalf("Transition() error = %v", err)
	}

	if record.CurrentState != domain.StateReservingInventory {
		t.Fatalf("current state = %q, want %q", record.CurrentState, domain.StateReservingInventory)
	}

	if len(repository.transitions) != 1 {
		t.Fatalf("transition writes = %d, want 1", len(repository.transitions))
	}

	if repository.transitions[0].FromState != domain.StateStarted || repository.transitions[0].ToState != domain.StateReservingInventory {
		t.Fatalf("transition = %+v", repository.transitions[0])
	}

	if len(repository.steps) != 3 {
		t.Fatalf("step writes = %d, want 3", len(repository.steps))
	}

	completedPreviousStep := repository.steps[1]
	if completedPreviousStep.StepName != "StartSaga" || completedPreviousStep.Status != domain.SagaStepStatusCompleted {
		t.Fatalf("completed previous step = %+v", completedPreviousStep)
	}

	startedNextStep := repository.steps[2]
	if startedNextStep.StepName != "ReserveInventory" || startedNextStep.Status != domain.SagaStepStatusInProgress {
		t.Fatalf("started next step = %+v", startedNextStep)
	}
}

func TestServiceTransitionReturnsRepositoryError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("write transition")
	repository := &recordingRepository{saveTransitionErr: wantErr}

	service := New(repository, func() time.Time { return time.Date(2026, time.June, 23, 10, 0, 0, 0, time.UTC) })
	if _, err := service.Start(context.Background(), "saga-1", "order-1"); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	_, err := service.Transition(context.Background(), "saga-1", domain.StateStarted, domain.StateReservingInventory, "inventory reservation started")
	if !errors.Is(err, wantErr) {
		t.Fatalf("Transition() error = %v, want %v", err, wantErr)
	}
}

type recordingRepository struct {
	sagas             []SagaRecord
	transitions       []TransitionRecord
	steps             []StepRecord
	pingErr           error
	saveSagaErr       error
	saveTransitionErr error
	saveStepErr       error
}

func (r *recordingRepository) Ping(context.Context) error {
	return r.pingErr
}

func (r *recordingRepository) SaveSaga(_ context.Context, record SagaRecord) error {
	if r.saveSagaErr != nil {
		return r.saveSagaErr
	}
	r.sagas = append(r.sagas, record)
	return nil
}

func (r *recordingRepository) SaveTransition(_ context.Context, record TransitionRecord) error {
	if r.saveTransitionErr != nil {
		return r.saveTransitionErr
	}
	r.transitions = append(r.transitions, record)
	return nil
}

func (r *recordingRepository) SaveStep(_ context.Context, record StepRecord) error {
	if r.saveStepErr != nil {
		return r.saveStepErr
	}
	r.steps = append(r.steps, record)
	return nil
}

type readyRepository struct {
	pingErr error
}

func (r *readyRepository) Ping(context.Context) error {
	return r.pingErr
}

func (*readyRepository) SaveSaga(context.Context, SagaRecord) error {
	return nil
}

func (*readyRepository) SaveTransition(context.Context, TransitionRecord) error {
	return nil
}

func (*readyRepository) SaveStep(context.Context, StepRecord) error {
	return nil
}
