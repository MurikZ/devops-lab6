package service

import (
	"context"
	"sync"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/google/uuid"

	"example.com/lab6/car"
)

type service struct {
	mu     sync.RWMutex
	cars   map[string]car.Car
	logger log.Logger
}

func New(logger log.Logger) car.Service {
	return &service{
		cars:   make(map[string]car.Car),
		logger: logger,
	}
}

func (s *service) Create(ctx context.Context, c car.Car) (string, error) {
	logger := log.With(s.logger, "method", "Create")

	c.ID = uuid.New().String()
	c.Sold = false

	s.mu.Lock()
	defer s.mu.Unlock()
	s.cars[c.ID] = c

	level.Info(logger).Log("id", c.ID)
	return c.ID, nil
}

func (s *service) GetByID(ctx context.Context, id string) (car.Car, error) {
	logger := log.With(s.logger, "method", "GetByID")

	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.cars[id]
	if !ok {
		level.Error(logger).Log("err", car.ErrCarNotFound)
		return car.Car{}, car.ErrCarNotFound
	}
	return c, nil
}

func (s *service) MarkSold(ctx context.Context, id string) error {
	logger := log.With(s.logger, "method", "MarkSold")

	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.cars[id]
	if !ok {
		level.Error(logger).Log("err", car.ErrCarNotFound)
		return car.ErrCarNotFound
	}

	c.Sold = true
	s.cars[id] = c
	return nil
}