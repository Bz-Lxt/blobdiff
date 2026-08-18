package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bz-Lxt/blobdiff/config"
	"github.com/Bz-Lxt/blobdiff/engine"
)

func openSrv(t *testing.T) (*Server, *engine.Engine) {
	t.Helper()
	e, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0", Port: 18107})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return New(e, ":0"), e
}

func TestHealth(t *testing.T) {
	s, _ := openSrv(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}
}

func TestIndexServesOpsPage(t *testing.T) {
	s, _ := openSrv(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("index %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !bytes.Contains([]byte(ct), []byte("text/html")) {
		t.Fatalf("content type %s", ct)
	}
}

func TestIngestAndList(t *testing.T) {
	s, _ := openSrv(t)
	body := bytes.NewBufferString("a body that is longer than one chunk surely yes")
	req := httptest.NewRequest(http.MethodPost, "/v1/blobs?name=hello", body)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 201 {
		t.Fatalf("ingest %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/blobs", nil)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("list %d", rr.Code)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("hello")) {
		t.Fatalf("list did not contain hello: %s", rr.Body.String())
	}
}

func TestSignatureAndDelta(t *testing.T) {
	s, e := openSrv(t)
	_, _ = e.Ingest(httptest.NewRequest(http.MethodPost, "/v1/blobs?name=old", nil).Context(), "old", bytes.Repeat([]byte("common-"), 200))

	req := httptest.NewRequest(http.MethodGet, "/v1/signature?name=old", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("signature %d %s", rr.Code, rr.Body.String())
	}
}

func TestDeleteEndpoint(t *testing.T) {
	s, e := openSrv(t)
	_, err := e.Ingest(httptest.NewRequest(http.MethodPost, "/v1/blobs", nil).Context(), "doomed", bytes.Repeat([]byte("delete me delete me"), 10))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodDelete, "/v1/blobs?name=doomed", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("delete %d %s", rr.Code, rr.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/blobs", nil)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if bytes.Contains(rr.Body.Bytes(), []byte("doomed")) {
		t.Fatalf("deleted blob still listed: %s", rr.Body.String())
	}
}
