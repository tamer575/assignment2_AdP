package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/tamer575/assignment2/internal/model"
	"github.com/tamer575/assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Int64
	start    time.Time
}

func NewServer(st *store.Store[string, string]) *Server {
	return &Server{store: st, start: time.Now()}
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", s.handleCreate)
	mux.HandleFunc("GET /data", s.handleList)
	mux.HandleFunc("GET /data/{key}", s.handleGet)
	mux.HandleFunc("DELETE /data/{key}", s.handleDelete)
	mux.HandleFunc("GET /stats", s.handleStats)
	return s.countRequests(mux)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}
func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var p model.Pair
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid JSON"})
		return
	}
	if p.Key == "" || p.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "key and value are required"})
		return
	}
	s.store.Set(p.Key, p.Value)
	writeJSON(w, http.StatusCreated, p)
}
func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}
func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	value, ok := s.store.Get(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "key " + key + " not found"})
		return
	}
	writeJSON(w, http.StatusOK, model.Pair{Key: key, Value: value})
}
func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "key " + key + " not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": key})
}
func (s *Server) Stats() model.Stats {
	return model.Stats{
		Requests:      s.requests.Load(),
		Keys:          len(s.store.Snapshot()),
		UptimeSeconds: int64(time.Since(s.start).Seconds()),
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Stats())
}
