package myhttp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/log"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"

	"example.com/lab6/transport"
)

func NewHandler(endpoints transport.Endpoints, logger log.Logger) http.Handler {
	r := mux.NewRouter()

	opts := []kithttp.ServerOption{
		kithttp.ServerErrorLogger(logger),
		kithttp.ServerErrorEncoder(encodeError),
	}

	r.Methods("POST").Path("/cars").Handler(kithttp.NewServer(
		endpoints.Create, decodeCreate, encodeResponse, opts...))

	r.Methods("GET").Path("/cars/{id}").Handler(kithttp.NewServer(
		endpoints.GetByID, decodeGetByID, encodeResponse, opts...))

	r.Methods("PATCH").Path("/cars/{id}/sold").Handler(kithttp.NewServer(
		endpoints.MarkSold, decodeMarkSold, encodeResponse, opts...))

	return r
}

func decodeCreate(_ context.Context, r *http.Request) (interface{}, error) {
	var req transport.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req.Car); err != nil {
		return nil, err
	}
	return req, nil
}

func decodeGetByID(_ context.Context, r *http.Request) (interface{}, error) {
	return transport.GetByIDRequest{ID: mux.Vars(r)["id"]}, nil
}

func decodeMarkSold(_ context.Context, r *http.Request) (interface{}, error) {
	return transport.MarkSoldRequest{ID: mux.Vars(r)["id"]}, nil
}

func encodeResponse(_ context.Context, w http.ResponseWriter, resp interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(resp)
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
}