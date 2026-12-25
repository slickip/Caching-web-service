package response

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/slickip/Caching-web-service/internal/apierror"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHandleErrorPassesThroughClientError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/register", nil)
	rec := httptest.NewRecorder()

	HandleError(rec, req, discardLogger(), apierror.Unauthorized(apierror.CodeUnauthenticated, "no token"))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	var body struct {
		Error ErrorPayload `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if body.Error.Text != "no token" {
		t.Errorf("error.text = %q, want %q", body.Error.Text, "no token")
	}
}

func TestHandleErrorHidesInternalCause(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/docs", nil)
	rec := httptest.NewRecorder()
	cause := errors.New("pq: connection refused on 10.0.0.5:5432")

	HandleError(rec, req, discardLogger(), apierror.Internal(apierror.CodeInternal, "db write failed", cause))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if got := rec.Body.String(); strings.Contains(got, "10.0.0.5") || strings.Contains(got, "connection refused") {
		t.Errorf("response leaked internal details: %s", got)
	}
}

func TestHandleErrorTreatsPlainErrorAsInternal(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/docs", nil)
	rec := httptest.NewRecorder()

	HandleError(rec, req, discardLogger(), errors.New("unexpected panic recovery value"))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "panic recovery value") {
		t.Errorf("response leaked internal details: %s", rec.Body.String())
	}
}
