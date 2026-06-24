package internal

import (
	"encoding/json"
	"net/http"
)

type Service interface {
	Add(int, int) int
	Subtract(int, int) int
	Multiply(int, int) int
	Divide(int, int) int
}

type Server struct {
	Service Service
}

type request struct {
	A int `json:"a"`
	B int `json:"b"`
}

type response struct {
	Result int `json:"result"`
}

func (srv *Server) Run() error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /add", srv.handleAdd)
	mux.HandleFunc("POST /subtract", srv.handleSubtract)
	mux.HandleFunc("POST /multiply", srv.handleMultiply)
	mux.HandleFunc("POST /divide", srv.handleDivide)
	return http.ListenAndServe(":9090", mux)
}

func handleRequest(w http.ResponseWriter, r *http.Request, fn func(int, int) int) {
	request := request{}
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = json.NewEncoder(w).Encode(response{Result: fn(request.A, request.B)})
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
