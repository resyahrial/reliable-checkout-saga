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
	service.subscribeRecordLedgerEntry()
	return service
}

func (s Service) Ready(ctx context.Context) error {
	if s.repository == nil {
		return fmt.Errorf("repository is required")
	}

	return s.repository.Ping(ctx)
}

func (s Service) subscribeRecordLedgerEntry() {
	if s.broker == nil {
		return
	}
	messages, err := s.broker.Subscribe(context.Background(), platformbroker.TopicRecordLedgerEntry)
	if err != nil {
		return
	}
	go func() {
		for msg := range messages {
			if err := s.handleRecordLedgerEntry(msg); err != nil {
				msg.Nack()
				continue
			}
			msg.Ack()
		}
	}()
}

func (s Service) handleRecordLedgerEntry(msg *message.Message) error {
	var command platformbroker.RecordLedgerEntry
	if err := json.Unmarshal(msg.Payload, &command); err != nil {
		return err
	}
	return platformbroker.PublishJSON(s.broker, platformbroker.TopicLedgerEntryRecorded, platformbroker.LedgerEntryRecorded(command), platformbroker.MetadataFromMessage(msg))
}
