package broker

import (
	"context"
	"fmt"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
)

type Broker struct {
	Provider   string
	Publisher  message.Publisher
	Subscriber message.Subscriber
	closer     interface{ Close() error }
}

func New(_ config.Config) Broker {
	logger := watermill.NewStdLogger(false, false)
	pubSub := gochannel.NewGoChannel(gochannel.Config{
		OutputChannelBuffer: 32,
		Persistent:          true,
	}, logger)

	return Broker{
		Provider:   "watermill-gochannel",
		Publisher:  pubSub,
		Subscriber: pubSub,
		closer:     pubSub,
	}
}

func (b *Broker) Close() error {
	if b == nil || b.closer == nil {
		return nil
	}

	return b.closer.Close()
}

func (b Broker) Subscribe(ctx context.Context, topic string) (<-chan *message.Message, error) {
	if b.Subscriber == nil {
		return nil, fmt.Errorf("subscriber is required")
	}

	return b.Subscriber.Subscribe(ctx, topic)
}

func (b Broker) Publish(topic string, messages ...*message.Message) error {
	if b.Publisher == nil {
		return fmt.Errorf("publisher is required")
	}

	return b.Publisher.Publish(topic, messages...)
}
