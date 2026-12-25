// Package middleware provides HTTP middleware shared by all routes:
// request ID propagation, structured access logging, and panic recovery.
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

type contextKey string

const (
	requestIDContextKey contextKey = "requestID"
)
const (
	requestIDHeader     = "X-Request-Id"
	requestIDByteLength = 16
)

// RequestID assigns unique ID to every request, reusing an inbound X-Request-Id heder
// when caller already supplied one (e.g. gateway or load balancer), so request can be traced end to end
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestIDHeader)
		if id == "" {
			id = generateRequestID()
		}
		w.Header().Set(requestIDHeader, id)
		ctx := context.WithValue(r.Context(), requestIDContextKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFromContext returns the request ID stored by RequestID, or "" if none is present
func RequestIDFromContext(ctx context.Context) string {
	id, ok := ctx.Value(requestIDContextKey).(string)
	if !ok {
		return ""
	}
	return id
}

func generateRequestID() string {
	buf := make([]byte, requestIDByteLength)
	if _, err := rand.Read(buf); err != nil {
		return "unavailable"
	}
	return hex.EncodeToString(buf)
}
