package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ThreeDotsLabs/watermill/message"
	platformbroker "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/broker"
)

// Repository is owned by the service layer so service behavior can be tested through mocks.
type Repository interface {
	Ping(context.Context) error
}

type Service struct {
	repository Repository
	broker     *platformbroker.Broker
}

type CreateOrderInput struct {
	OrderID       string
	CustomerID    string
	SagaID        string
	Amount        int64
	Currency      string
	TraceID       string
	CorrelationID string
}

func New(repository Repository, broker *platformbroker.Broker) Service {
	service := Service{repository: repository, broker: broker}
	service.subscribeConfirmOrder()
	return service
}

func (s Service) Ready(ctx context.Context) error {
	if s.repository == nil {
		return fmt.Errorf("repository is required")
	}

	return s.repository.Ping(ctx)
}

func (s Service) CreateOrder(_ context.Context, input CreateOrderInput) error {
	if s.broker == nil {
		return fmt.Errorf("broker is required")
	}

	return platformbroker.PublishJSON(s.broker, platformbroker.TopicOrderCreated, platformbroker.OrderCreated{
		OrderID:    input.OrderID,
		CustomerID: input.CustomerID,
		SagaID:     input.SagaID,
		Amount:     input.Amount,
		Currency:   input.Currency,
		TraceID:    input.TraceID,
	}, platformbroker.Metadata{TraceID: input.TraceID, CorrelationID: input.CorrelationID})
}

func (s Service) subscribeConfirmOrder() {
	if s.broker == nil {
		return
	}

	messages, err := s.broker.Subscribe(context.Background(), platformbroker.TopicConfirmOrder)
	if err != nil {
		return
	}

	go func() {
		for msg := range messages {
			if err := s.handleConfirmOrder(msg); err != nil {
				msg.Nack()
				continue
			}
			msg.Ack()
		}
	}()
}

func (s Service) handleConfirmOrder(msg *message.Message) error {
	var command platformbroker.ConfirmOrder
	if err := json.Unmarshal(msg.Payload, &command); err != nil {
		return err
	}

	metadata := platformbroker.MetadataFromMessage(msg)
	return platformbroker.PublishJSON(s.broker, platformbroker.TopicOrderConfirmed, platformbroker.OrderConfirmed(command), metadata)
}
