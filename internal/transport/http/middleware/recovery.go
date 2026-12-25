package middleware

import (
	"log/slog"
	"net/http"

	"github.com/slickip/Caching-web-service/internal/apierror"
	"github.com/slickip/Caching-web-service/internal/transport/http/response"
)

// Recovery turns panic in any downstream handler into logged 500
// response instead of crashing process or leaking a Go stack trace to client
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.Error("panic recovered",
						"panic", recovered,
						"method", r.Method,
						"path", r.URL.Path,
						"request_id", RequestIDFromContext(r.Context()),
					)
					response.WriteError(w, r, apierror.Internal(apierror.CodeInternal, "internal server error", nil))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
