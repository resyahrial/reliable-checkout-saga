package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga/domain"
	platformbroker "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/broker"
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
	broker     *platformbroker.Broker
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

func New(repository Repository, deps ...any) Service {
	clock := time.Now
	var broker *platformbroker.Broker

	for _, dep := range deps {
		switch typed := dep.(type) {
		case func() time.Time:
			if typed != nil {
				clock = typed
			}
		case *platformbroker.Broker:
			broker = typed
		}
	}

	service := Service{repository: repository, now: clock, broker: broker}
	service.subscribe(platformbroker.TopicOrderCreated, service.handleOrderCreated)
	service.subscribe(platformbroker.TopicInventoryReserved, service.handleInventoryReserved)
	service.subscribe(platformbroker.TopicPaymentAuthorized, service.handlePaymentAuthorized)
	service.subscribe(platformbroker.TopicPaymentCaptured, service.handlePaymentCaptured)
	service.subscribe(platformbroker.TopicLedgerEntryRecorded, service.handleLedgerEntryRecorded)
	service.subscribe(platformbroker.TopicOrderConfirmed, service.handleOrderConfirmed)
	return service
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

func (s Service) subscribe(topic string, handler func(*message.Message) error) {
	if s.broker == nil {
		return
	}

	messages, err := s.broker.Subscribe(context.Background(), topic)
	if err != nil {
		return
	}

	go func() {
		for msg := range messages {
			if err := handler(msg); err != nil {
				msg.Nack()
				continue
			}
			msg.Ack()
		}
	}()
}

func (s Service) handleOrderCreated(msg *message.Message) error {
	var event platformbroker.OrderCreated
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicReserveInventory, platformbroker.ReserveInventory{
		OrderID:    event.OrderID,
		CustomerID: event.CustomerID,
		SagaID:     event.SagaID,
		Amount:     event.Amount,
		Currency:   event.Currency,
		TraceID:    event.TraceID,
		SKU:        "baseline-sku",
		Quantity:   1,
	}, platformbroker.MetadataFromMessage(msg))
}

func (s Service) handleInventoryReserved(msg *message.Message) error {
	var event platformbroker.InventoryReserved
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicAuthorizePayment, platformbroker.AuthorizePayment{
		OrderID:        event.OrderID,
		CustomerID:     event.CustomerID,
		SagaID:         event.SagaID,
		Amount:         event.Amount,
		Currency:       event.Currency,
		TraceID:        event.TraceID,
		IdempotencyKey: event.SagaID + ":authorize",
	}, platformbroker.MetadataFromMessage(msg))
}

func (s Service) handlePaymentAuthorized(msg *message.Message) error {
	var event platformbroker.PaymentAuthorized
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicCapturePayment, platformbroker.CapturePayment(event), platformbroker.MetadataFromMessage(msg))
}

func (s Service) handlePaymentCaptured(msg *message.Message) error {
	var event platformbroker.PaymentCaptured
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicRecordLedgerEntry, platformbroker.RecordLedgerEntry(event), platformbroker.MetadataFromMessage(msg))
}

func (s Service) handleLedgerEntryRecorded(msg *message.Message) error {
	var event platformbroker.LedgerEntryRecorded
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicConfirmOrder, platformbroker.ConfirmOrder{
		OrderID:    event.OrderID,
		CustomerID: event.CustomerID,
		SagaID:     event.SagaID,
		TraceID:    event.TraceID,
	}, platformbroker.MetadataFromMessage(msg))
}

func (s Service) handleOrderConfirmed(msg *message.Message) error {
	var event platformbroker.OrderConfirmed
	if err := json.Unmarshal(msg.Payload, &event); err != nil {
		return err
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicSendNotification, platformbroker.SendNotification(event), platformbroker.MetadataFromMessage(msg))
}
