package internal

import (
	"context"
	"encoding/json"
	"net/http"
)

type Service interface {
	Add(context.Context, int, int) (int, error)
	Subtract(context.Context, int, int) (int, error)
	Multiply(context.Context, int, int) (int, error)
	Divide(context.Context, int, int) (int, error)
}

type Server struct {
	Service Service
}

func (srv *Server) Run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /add", srv.handleAdd)
	mux.HandleFunc("POST /subtract", srv.handleSubtract)
	mux.HandleFunc("POST /multiply", srv.handleMultiply)
	mux.HandleFunc("POST /divide", srv.handleDivide)
	return http.ListenAndServe(":9091", mux)
}

func handleRequest(w http.ResponseWriter, r *http.Request, fn func(context.Context, int, int) (int, error)) {
	request := request{}
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := fn(r.Context(), request.A, request.B)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	err = json.NewEncoder(w).Encode(response{Result: result})
}

func (srv *Server) handleAdd(w http.ResponseWriter, r *http.Request) {
	handleRequest(w, r, srv.Service.Add)
}

func (srv *Server) handleSubtract(w http.ResponseWriter, r *http.Request) {
	handleRequest(w, r, srv.Service.Subtract)
}

func (srv *Server) handleMultiply(w http.ResponseWriter, r *http.Request) {
	handleRequest(w, r, srv.Service.Multiply)
}

func (srv *Server) handleDivide(w http.ResponseWriter, r *http.Request) {
	handleRequest(w, r, srv.Service.Divide)
}
