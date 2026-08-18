package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Bz-Lxt/blobdiff/engine"
)

// Server wires the engine to an HTTP mux. The ops page is served from an
// embedded filesystem so the binary is self-contained and the compose stack
// does not need to mount a web directory.
type Server struct {
	eng  *engine.Engine
	addr string
	http *http.Server
}

// New returns a Server bound to addr. An empty addr defaults to :8080.
func New(e *engine.Engine, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{eng: e, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/blobs", s.handleBlobs)
	mux.HandleFunc("/v1/blob/", s.handleBlobDetail)
	mux.HandleFunc("/v1/signature", s.handleSignature)
	mux.HandleFunc("/v1/delta", s.handleDelta)
	mux.HandleFunc("/v1/apply", s.handleApply)
	mux.HandleFunc("/v1/verify", s.handleVerify)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/v1/events", s.handleEvents)
	mux.HandleFunc("/v1/asset/", s.handleAsset)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown stops the server gracefully.
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Handler exposes the underlying handler for in-process testing.
func (s *Server) Handler() http.Handler { return s.http.Handler }

// writeJSON emits a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// readJSON decodes the request body into v. An empty body is tolerated.
func readJSON(r *http.Request, v any) error {
	if r.Body == nil {
		return nil
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		if err.Error() == "EOF" {
			return nil
		}
		return err
	}
	return nil
}
