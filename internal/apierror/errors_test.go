package apierror

import (
	"errors"
	"net/http"
	"testing"
)

func TestKindHTTPStatus(t *testing.T) {
	cases := []struct {
		kind Kind
		want int
	}{
		{KindBadRequest, http.StatusBadRequest},
		{KindUnauthorized, http.StatusUnauthorized},
		{KindForbidden, http.StatusForbidden},
		{KindNotFound, http.StatusBadRequest},
		{KindMethodNotAllowed, http.StatusMethodNotAllowed},
		{KindInternal, http.StatusInternalServerError},
		{KindNotImplemented, http.StatusNotImplemented},
	}
	for _, tc := range cases {
		if got := tc.kind.HTTPStatus(); got != tc.want {
			t.Errorf("Kind(%d).HTTPStatus() = %d, want %d", tc.kind, got, tc.want)
		}
	}
}

func TestErrorMessageWithoutCause(t *testing.T) {
	err := BadRequest(CodeValidation, "invalid login")
	if err.Error() != "invalid login" {
		t.Errorf("Error() = %q, want %q", err.Error(), "invalid login")
	}
}

func TestErrorMessageWithCause(t *testing.T) {
	cause := errors.New("connection refused")
	err := Internal(CodeInternal, "internal server error", cause)
	if err.Error() == "internal server error" {
		t.Error("Error() should include the wrapped cause")
	}
}

func TestErrorUnwrap(t *testing.T) {
	cause := errors.New("db is down")
	err := Internal(CodeInternal, "internal server error", cause)

	if !errors.Is(err, cause) {
		t.Error("errors.Is(err, cause) = false, want true")
	}

	var target *Error
	if !errors.As(err, &target) {
		t.Fatal("errors.As(err, &target) = false, want true")
	}
	if target.Code != CodeInternal {
		t.Errorf("target.Code = %d, want %d", target.Code, CodeInternal)
	}
}

func TestConstructorsSetExpectedKind(t *testing.T) {
	cases := []struct {
		name string
		err  *Error
		kind Kind
	}{
		{"BadRequest", BadRequest(CodeValidation, "x"), KindBadRequest},
		{"Unauthorized", Unauthorized(CodeUnauthenticated, "x"), KindUnauthorized},
		{"Forbidden", Forbidden(CodeAccessDenied, "x"), KindForbidden},
		{"NotFound", NotFound(CodeDocumentNotFound, "x"), KindNotFound},
		{"MethodNotAllowed", MethodNotAllowed(CodeMethodNotAllowed, "x"), KindMethodNotAllowed},
		{"NotImplemented", NotImplemented(CodeNotImplemented, "x"), KindNotImplemented},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Kind != tc.kind {
				t.Errorf("Kind = %v, want %v", tc.err.Kind, tc.kind)
			}
			if tc.err.HTTPStatus() != tc.kind.HTTPStatus() {
				t.Errorf("HTTPStatus() = %d, want %d", tc.err.HTTPStatus(), tc.kind.HTTPStatus())
			}
		})
	}
}
