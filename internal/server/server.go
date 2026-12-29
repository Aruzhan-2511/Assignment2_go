package server

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/Aruzhan-2511/Assignment2_go/internal/model"
	"github.com/Aruzhan-2511/Assignment2_go/internal/store"
)

type Server struct {
	data     *store.Store[string, string]
	requests atomic.Int64
	start    time.Time
}

func NewServer() *Server {
	return &Server{
		data:  store.NewStore[string, string](),
		start: time.Now(),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /data", s.getAllData)
	mux.HandleFunc("POST /data", s.createData)
	mux.HandleFunc("GET /data/{key}", s.getData)
	mux.HandleFunc("DELETE /data/{key}", s.deleteData)
	mux.HandleFunc("GET /stats", s.getStats)

	mux.HandleFunc("/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/data/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/stats", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "route not found")
	})

	return s.countRequests(mux)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func (s *Server) getAllData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.data.Snapshot())
}

func (s *Server) createData(w http.ResponseWriter, r *http.Request) {
	var pair model.DataRequest

	err := json.NewDecoder(r.Body).Decode(&pair)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if pair.Key == "" || pair.Value == "" {
		writeError(w, http.StatusBadRequest, "key and value are required")
		return
	}

	s.data.Set(pair.Key, pair.Value)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(pair)
}

func (s *Server) getData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	value, ok := s.data.Get(key)

	if !ok {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"key":   key,
		"value": value,
	})
}

func (s *Server) deleteData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	if !s.data.Delete(key) {
		writeError(w, http.StatusNotFound, "key "+key+" not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "key deleted",
	})
}

func (s *Server) getStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]int64{
		"requests":       s.requests.Load(),
		"keys":           int64(len(s.data.Snapshot())),
		"uptime_seconds": int64(time.Since(s.start).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) GetStats() (int64, int) {
	return s.requests.Load(), len(s.data.Snapshot())
}
