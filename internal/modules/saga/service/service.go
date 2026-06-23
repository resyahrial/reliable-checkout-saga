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
