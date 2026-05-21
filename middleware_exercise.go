package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type Response struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

type HttpMiddleware interface {
	Logging(http.HandlerFunc) http.HandlerFunc
	Auth(http.HandlerFunc) http.HandlerFunc
}

type middleware struct {
	requestCount atomic.Int32
}

func NewMiddleware() HttpMiddleware {
	return &middleware{}
}

func (m *middleware) Logging(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.requestCount.Add(1)
		start := time.Now()
		next(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	}
}

func (m *middleware) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(Response{Error: "unauthorized"})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("encode error:", err)
	}
}

func handleGetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, Response{Error: "method not allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, Response{Error: "missing id"})
		return
	}

	writeJSON(w, http.StatusOK, Response{Data: fmt.Sprintf("user:%s", id)})
}

// func main() {
// 	mux := http.NewServeMux()
// 	m := NewMiddleware()
// 	mux.HandleFunc("/user", m.Logging(m.Auth(handleGetUser)))
// 	http.ListenAndServe(":8080", mux)
// }
