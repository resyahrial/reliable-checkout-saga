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
	service.subscribeReserveInventory()
	return service
}

func (s Service) Ready(ctx context.Context) error {
	if s.repository == nil {
		return fmt.Errorf("repository is required")
	}

	return s.repository.Ping(ctx)
}

func (s Service) subscribeReserveInventory() {
	if s.broker == nil {
		return
	}
	messages, err := s.broker.Subscribe(context.Background(), platformbroker.TopicReserveInventory)
	if err != nil {
		return
	}
	go func() {
		for msg := range messages {
			if err := s.handleReserveInventory(msg); err != nil {
				msg.Nack()
				continue
			}
			msg.Ack()
		}
	}()
}

func (s Service) handleReserveInventory(msg *message.Message) error {
	var command platformbroker.ReserveInventory
	if err := json.Unmarshal(msg.Payload, &command); err != nil {
		return err
	}
	return platformbroker.PublishJSON(s.broker, platformbroker.TopicInventoryReserved, platformbroker.InventoryReserved(command), platformbroker.MetadataFromMessage(msg))
}
