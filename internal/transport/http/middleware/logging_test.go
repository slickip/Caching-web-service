package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggingRecordsStatusAndSize(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	const responseBody = "created"
	handler := Logging(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(responseBody))
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/docs", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var logged map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("invalid log line JSON: %v", err)
	}
	if logged["status"] != float64(http.StatusCreated) {
		t.Errorf("logged status = %v, want %d", logged["status"], http.StatusCreated)
	}
	if logged["bytes"] != float64(len(responseBody)) {
		t.Errorf("logged bytes = %v, want %d", logged["bytes"], len(responseBody))
	}
	if logged["method"] != http.MethodPost {
		t.Errorf("logged method = %v, want %q", logged["method"], http.MethodPost)
	}
}

func TestLoggingDefaultsToOKWhenHandlerWritesWithoutHeader(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	handler := Logging(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var logged map[string]any
	if err := json.Unmarshal(buf.Bytes(), &logged); err != nil {
		t.Fatalf("invalid log line JSON: %v", err)
	}
	if logged["status"] != float64(http.StatusOK) {
		t.Errorf("logged status = %v, want %d", logged["status"], http.StatusOK)
	}
}
