package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	inventoryservice "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/inventory/service"
	ledgerservice "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/ledger/service"
	notificationservice "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification/service"
	servicemocks "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/order/service/mocks"
	paymentservice "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/payment/service"
	sagaservice "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/saga/service"
	platformbroker "github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/broker"
	"github.com/ranggasyahrial/reliable-checkout-saga/internal/platform/config"
	"github.com/stretchr/testify/mock"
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

	repository := servicemocks.Repository{}
	repository.On("Ping", mock.Anything).Return(nil)

	err := New(&repository, nil).Ready(context.Background())
	if err != nil {
		t.Fatalf("Ready() error = %v", err)
	}

	repository.AssertExpectations(t)
}

func TestServiceReadyReturnsRepositoryError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("storage unavailable")
	repository := servicemocks.Repository{}
	repository.On("Ping", mock.Anything).Return(wantErr)

	err := New(&repository, nil).Ready(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Ready() error = %v, want %v", err, wantErr)
	}

	repository.AssertExpectations(t)
}

func TestCreateOrderPublishesOrderCreatedWithMetadata(t *testing.T) {
	t.Parallel()

	sharedBroker := platformbroker.New(config.Config{})
	defer sharedBroker.Close()

	service := New(nil, &sharedBroker)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	messages, err := sharedBroker.Subscribe(ctx, platformbroker.TopicOrderCreated)
	if err != nil {
		t.Fatalf("Subscribe() error = %v", err)
	}

	err = service.CreateOrder(ctx, CreateOrderInput{
		OrderID:       "ord-1",
		CustomerID:    "cust-1",
		SagaID:        "saga-1",
		Amount:        1500,
		Currency:      "USD",
		TraceID:       "trace-1",
		CorrelationID: "corr-1",
	})
	if err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}

	select {
	case msg := <-messages:
		defer msg.Ack()

		var event platformbroker.OrderCreated
		if err := json.Unmarshal(msg.Payload, &event); err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if event.OrderID != "ord-1" {
			t.Fatalf("order id = %q, want %q", event.OrderID, "ord-1")
		}

		if got := msg.Metadata.Get(platformbroker.MetadataTraceID); got != "trace-1" {
			t.Fatalf("trace metadata = %q, want %q", got, "trace-1")
		}

		if got := msg.Metadata.Get(platformbroker.MetadataCorrelationID); got != "corr-1" {
			t.Fatalf("correlation metadata = %q, want %q", got, "corr-1")
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for order created message")
	}
}

func TestHappyPathPublishesNotificationSentWithPropagatedMetadata(t *testing.T) {
	t.Parallel()

	sharedBroker := platformbroker.New(config.Config{})
	defer sharedBroker.Close()

	_ = sagaservice.New(nil, &sharedBroker)
	_ = inventoryservice.New(nil, &sharedBroker)
	_ = paymentservice.New(nil, &sharedBroker)
	_ = ledgerservice.New(nil, &sharedBroker)
	orderService := New(nil, &sharedBroker)
	_ = notificationservice.New(nil, &sharedBroker)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	messages, err := sharedBroker.Subscribe(ctx, platformbroker.TopicNotificationSent)
	if err != nil {
		t.Fatalf("Subscribe() error = %v", err)
	}

	err = orderService.CreateOrder(ctx, CreateOrderInput{
		OrderID:       "ord-2",
		CustomerID:    "cust-2",
		SagaID:        "saga-2",
		Amount:        2200,
		Currency:      "USD",
		TraceID:       "trace-2",
		CorrelationID: "corr-2",
	})
	if err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}

	select {
	case msg := <-messages:
		defer msg.Ack()

		var event platformbroker.NotificationSent
		if err := json.Unmarshal(msg.Payload, &event); err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if event.OrderID != "ord-2" {
			t.Fatalf("order id = %q, want %q", event.OrderID, "ord-2")
		}

		if got := msg.Metadata.Get(platformbroker.MetadataTraceID); got != "trace-2" {
			t.Fatalf("trace metadata = %q, want %q", got, "trace-2")
		}

		if got := msg.Metadata.Get(platformbroker.MetadataCorrelationID); got != "corr-2" {
			t.Fatalf("correlation metadata = %q, want %q", got, "corr-2")
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for notification sent message")
	}
}
