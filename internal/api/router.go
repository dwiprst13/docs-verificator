package api

import (
	"net/http"

	v1 "mr-validator/internal/api/v1"
)

type Router struct {
	mux *http.ServeMux
}

func NewRouter(handler *v1.Handler) *Router {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/records", handler.CreateRecord)
	mux.HandleFunc("/api/v1/verify", handler.VerifyRecord)

	return &Router{mux: mux}
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}
