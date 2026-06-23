package service

import (
	"context"
	"errors"
	"testing"

	servicemocks "github.com/ranggasyahrial/reliable-checkout-saga/internal/modules/notification/service/mocks"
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
