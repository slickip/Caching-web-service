package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/slickip/Caching-web-service/internal/apierror"
)

func TestWriteSuccessOmitsEmptyFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/docs", nil)
	rec := httptest.NewRecorder()

	WriteSuccess(rec, req, http.StatusOK, map[string]string{"login": "testuser"}, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if _, ok := raw["data"]; ok {
		t.Error("data field present, want omitted")
	}
	if _, ok := raw["error"]; ok {
		t.Error("error field present, want omitted")
	}
	if _, ok := raw["response"]; !ok {
		t.Error("response field absent, want present")
	}
}

func TestWriteSuccessHeadHasNoBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodHead, "/api/docs", nil)
	rec := httptest.NewRecorder()

	WriteSuccess(rec, req, http.StatusOK, nil, map[string]string{"docs": "..."})

	if rec.Body.Len() != 0 {
		t.Errorf("HEAD response body length = %d, want 0", rec.Body.Len())
	}
	wantLength := strconv.Itoa(len(`{"data":{"docs":"..."}}`))
	if got := rec.Header().Get("Content-Length"); got != wantLength {
		t.Errorf("Content-Length = %q, want %q", got, wantLength)
	}
}

func TestWriteErrorUsesErrorHTTPStatus(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/register", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, apierror.Forbidden(apierror.CodeAccessDenied, "no access"))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}

	var body struct {
		Error *ErrorPayload `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if body.Error == nil {
		t.Fatal("error field absent, want present")
	}
	if body.Error.Code != apierror.CodeAccessDenied {
		t.Errorf("error.code = %d, want %d", body.Error.Code, apierror.CodeAccessDenied)
	}
	if body.Error.Text != "no access" {
		t.Errorf("error.text = %q, want %q", body.Error.Text, "no access")
	}
}

func TestWriteErrorHeadHasNoBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodHead, "/api/docs/some-id", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, apierror.NotFound(apierror.CodeDocumentNotFound, "not found"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD response body length = %d, want 0", rec.Body.Len())
	}
}
