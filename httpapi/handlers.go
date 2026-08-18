package httpapi

import (
	"io"
	"net/http"
	"strconv"

	"github.com/Bz-Lxt/blobdiff/types"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "port": s.eng.Config().Port})
}

func (s *Server) handleBlobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		got, err := s.eng.List(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, got)
	case http.MethodPost:
		name := r.URL.Query().Get("name")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		got, err := s.eng.Ingest(r.Context(), name, body)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, got)
	case http.MethodDelete:
		name := r.URL.Query().Get("name")
		if name == "" {
			writeJSON(w, 400, map[string]string{"error": "missing name"})
			return
		}
		got, err := s.eng.Delete(r.Context(), name)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"deleted": got.Name, "bytes": got.Bytes})
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

func (s *Server) handleBlobDetail(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/v1/blob/"):]
	if name == "" {
		writeJSON(w, 400, map[string]string{"error": "missing name"})
		return
	}
	blob, refs, err := s.eng.BlobDetail(r.Context(), name)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"blob": blob, "chunks": refs})
}

func (s *Server) handleSignature(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		writeJSON(w, 400, map[string]string{"error": "missing name"})
		return
	}
	got, err := s.eng.Signature(r.Context(), name)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, got)
}

func (s *Server) handleDelta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	from := r.URL.Query().Get("from")
	if from == "" {
		writeJSON(w, 400, map[string]string{"error": "missing from"})
		return
	}
	sig, err := s.eng.Signature(r.Context(), from)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	d, err := s.eng.Delta(r.Context(), sig, body)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, d)
}

func (s *Server) handleApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		writeJSON(w, 400, map[string]string{"error": "missing name"})
		return
	}
	var d types.Delta
	if err := readJSON(r, &d); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	got, err := s.eng.Apply(r.Context(), name, d)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, got)
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		writeJSON(w, 400, map[string]string{"error": "missing name"})
		return
	}
	ok, err := s.eng.Verify(r.Context(), name)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": ok, "name": name})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := s.eng.Stats()
	writeJSON(w, 200, stats)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	evs := s.eng.Events()
	if n > 0 && n < len(evs) {
		evs = evs[len(evs)-n:]
	}
	writeJSON(w, 200, evs)
}

func statusOf(err error) int {
	switch err {
	case types.ErrInvalid:
		return 400
	case types.ErrNotFound:
		return 404
	case types.ErrQuota, types.ErrConflict:
		return 409
	case types.ErrCanceled:
		return 499
	case types.ErrIntegrity:
		return 422
	default:
		return 500
	}
}

func (s *Server) handleAsset(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[len("/v1/asset/"):]
	data, err := AssetReader(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case hasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case hasSuffix(name, ".html"):
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	_, _ = w.Write(data)
}

func hasSuffix(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}
