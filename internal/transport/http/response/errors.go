package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/slickip/Caching-web-service/internal/apierror"
)

func HandleError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	var apiErr *apierror.Error
	if !errors.As(err, &apiErr) {
		logger.Error("unhandled error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
		)
		WriteError(w, r, apierror.Internal(apierror.CodeInternal, "internal server error", nil))
		return
	}

	if apiErr.Kind == apierror.KindInternal {
		logger.Error("internal error",
			"error", apiErr.Unwrap(),
			"message", apiErr.Message,
			"method", r.Method,
			"path", r.URL.Path,
		)
		WriteError(w, r, apierror.Internal(apiErr.Code, "internal server error", nil))
		return
	}

	WriteError(w, r, apiErr)
}
