package broker

import (
	"encoding/json"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

type Metadata struct {
	TraceID       string
	CorrelationID string
}

func PublishJSON[T any](b *Broker, topic string, payload T, metadata Metadata) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	msg := message.NewMessage(watermill.NewUUID(), body)
	applyMetadata(msg, metadata)
	return b.Publish(topic, msg)
}

func MetadataFromMessage(msg *message.Message) Metadata {
	if msg == nil {
		return Metadata{}
	}

	return Metadata{
		TraceID:       msg.Metadata.Get(MetadataTraceID),
		CorrelationID: msg.Metadata.Get(MetadataCorrelationID),
	}
}

func applyMetadata(msg *message.Message, metadata Metadata) {
	if metadata.TraceID != "" {
		msg.Metadata.Set(MetadataTraceID, metadata.TraceID)
	}
	if metadata.CorrelationID == "" {
		metadata.CorrelationID = watermill.NewUUID()
	}
	msg.Metadata.Set(MetadataCorrelationID, metadata.CorrelationID)
}
