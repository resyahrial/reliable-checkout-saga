package service

import (
	"context"
	"fmt"
)

// Repository is owned by the service layer so service behavior can be tested through mocks.
type Repository interface {
	Ping(context.Context) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) Service {
	return Service{repository: repository}
}

func (s Service) Ready(ctx context.Context) error {
	if s.repository == nil {
		return fmt.Errorf("repository is required")
	}

	return s.repository.Ping(ctx)
}
