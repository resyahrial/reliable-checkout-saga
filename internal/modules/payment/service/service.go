package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ThreeDotsLabs/watermill/message"
	platformbroker "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/broker"
)

type Repository interface {
	Ping(context.Context) error
}

type Service struct {
	repository Repository
	broker     *platformbroker.Broker
}

func New(repository Repository, broker *platformbroker.Broker) Service {
	service := Service{repository: repository, broker: broker}
	service.subscribe(platformbroker.TopicAuthorizePayment, service.handleAuthorizePayment)
	service.subscribe(platformbroker.TopicCapturePayment, service.handleCapturePayment)
	return service
}

func (s Service) Ready(ctx context.Context) error {
	if s.repository == nil {
		return fmt.Errorf("repository is required")
	}

	return s.repository.Ping(ctx)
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

func (s Service) handleAuthorizePayment(msg *message.Message) error {
	var command platformbroker.AuthorizePayment
	if err := json.Unmarshal(msg.Payload, &command); err != nil {
		return err
	}
	return platformbroker.PublishJSON(s.broker, platformbroker.TopicPaymentAuthorized, platformbroker.PaymentAuthorized{
		PaymentID:      command.OrderID + "-payment",
		OrderID:        command.OrderID,
		CustomerID:     command.CustomerID,
		SagaID:         command.SagaID,
		Amount:         command.Amount,
		Currency:       command.Currency,
		TraceID:        command.TraceID,
		IdempotencyKey: command.IdempotencyKey,
	}, platformbroker.MetadataFromMessage(msg))
}

func (s Service) handleCapturePayment(msg *message.Message) error {
	var command platformbroker.CapturePayment
	if err := json.Unmarshal(msg.Payload, &command); err != nil {
		return err
	}
	return platformbroker.PublishJSON(s.broker, platformbroker.TopicPaymentCaptured, platformbroker.PaymentCaptured(command), platformbroker.MetadataFromMessage(msg))
}
