// package response implements the APIs single response envelope:
//
//	{
//	  "error":    { "code": 123, "text": "so sad" },
//	  "response": { ... },
//	  "data":     { ... }
//	}
//
// error, response and data are only present when populated. HEAD requests
// receive the same status and headers as the equivalent GET, but never body
package response

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/slickip/Caching-web-service/internal/apierror"
)

const fallbackErrorBody = `{"error":{"code":50000,"text":"internal server error"}}`

// Envelope is single response shape returned by every endpoint
type Envelope struct {
	Error    *ErrorPayload `json:"error,omitempty"`
	Response any           `json:"response,omitempty"`
	Data     any           `json:"data,omitempty"`
}

// ErrorPayload is envelope's "error" field
type ErrorPayload struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

// WriteSuccess writes a 2xx envelope. Either payload may be nil; corresponding envelope field is then omitted entirely
func WriteSuccess(w http.ResponseWriter, r *http.Request, status int, responsePayload, dataPayload any) {
	writeJSON(w, r, status, Envelope{Response: responsePayload, Data: dataPayload})
}

// WriteError writes an error envelope using the status carried by err
func WriteError(w http.ResponseWriter, r *http.Request, err *apierror.Error) {
	writeJSON(w, r, err.HTTPStatus(), Envelope{
		Error: &ErrorPayload{Code: err.Code, Text: err.Message},
	})
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, envelope Envelope) {
	body, marshalErr := json.Marshal(envelope)
	if marshalErr != nil {
		status = http.StatusInternalServerError
		body = []byte(fallbackErrorBody)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)

	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(body)
}
