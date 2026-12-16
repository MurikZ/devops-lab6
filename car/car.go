package car

import (
	"context"
	"errors"
)

var (
	ErrCarNotFound = errors.New("car not found")
	ErrRepository  = errors.New("repository error")
)

type Car struct {
	ID    string  `json:"id,omitempty"`
	Brand string  `json:"brand"`
	Model string  `json:"model"`
	Year  int     `json:"year"`
	Price float64 `json:"price"`
	Sold  bool    `json:"sold"`
}

type Service interface {
	Create(ctx context.Context, car Car) (string, error)
	GetByID(ctx context.Context, id string) (Car, error)
	MarkSold(ctx context.Context, id string) error
}