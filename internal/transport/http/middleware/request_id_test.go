package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDGeneratesWhenAbsent(t *testing.T) {
	var seenID string
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = RequestIDFromContext(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if seenID == "" {
		t.Fatal("request ID in context is empty, want generated value")
	}
	if got := rec.Header().Get(requestIDHeader); got != seenID {
		t.Errorf("response header %s = %q, want %q", requestIDHeader, got, seenID)
	}
}

func TestRequestIDReusesInboundHeader(t *testing.T) {
	const inboundID = "client-supplied-id"
	var seenID string
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenID = RequestIDFromContext(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set(requestIDHeader, inboundID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if seenID != inboundID {
		t.Errorf("request ID = %q, want %q", seenID, inboundID)
	}
	if got := rec.Header().Get(requestIDHeader); got != inboundID {
		t.Errorf("response header %s = %q, want %q", requestIDHeader, got, inboundID)
	}
}

func TestRequestIDFromContextWithoutMiddleware(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	if got := RequestIDFromContext(req.Context()); got != "" {
		t.Errorf("RequestIDFromContext() = %q, want empty", got)
	}
}
