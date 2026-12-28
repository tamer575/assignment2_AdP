package server

import (
	"net/http"
	"strings"

	"github.com/tamer575/assignment2/internal/model"
)

type statusRecorder struct {
	header http.Header
	status int
}

func (r *statusRecorder) Header() http.Header {
	return r.header
}
func (r *statusRecorder) Write(b []byte) (int, error) {
	return len(b), nil
}
func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
}

func (s *Server) countRequests(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		h, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		rec := &statusRecorder{header: http.Header{}}
		h.ServeHTTP(rec, r)
		if allow := rec.header.Get("Allow"); allow != "" {
			w.Header().Set("Allow", allow)
		}
		msg := strings.ToLower(http.StatusText(rec.status))
		writeJSON(w, rec.status, model.ErrorResponse{Error: msg})
	})
}
