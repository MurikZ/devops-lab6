package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"example.com/lab6/car"
)

type CreateRequest struct {
	Car car.Car
}

type CreateResponse struct {
	ID  string `json:"id"`
	Err error  `json:"error,omitempty"`
}

type GetByIDRequest struct {
	ID string `json:"id"`
}

type GetByIDResponse struct {
	Car car.Car `json:"car"`
	Err error   `json:"error,omitempty"`
}

type MarkSoldRequest struct {
	ID string `json:"id"`
}

type MarkSoldResponse struct {
	Err error `json:"error,omitempty"`
}

type Endpoints struct {
	Create   endpoint.Endpoint
	GetByID  endpoint.Endpoint
	MarkSold endpoint.Endpoint
}

func MakeEndpoints(s car.Service) Endpoints {
	return Endpoints{
		Create:   makeCreate(s),
		GetByID:  makeGetByID(s),
		MarkSold: makeMarkSold(s),
	}
}

func makeCreate(s car.Service) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		r := req.(CreateRequest)
		id, err := s.Create(ctx, r.Car)
		return CreateResponse{ID: id, Err: err}, nil
	}
}

func makeGetByID(s car.Service) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		r := req.(GetByIDRequest)
		c, err := s.GetByID(ctx, r.ID)
		return GetByIDResponse{Car: c, Err: err}, nil
	}
}

func makeMarkSold(s car.Service) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		r := req.(MarkSoldRequest)
		err := s.MarkSold(ctx, r.ID)
		return MarkSoldResponse{Err: err}, nil
	}
}