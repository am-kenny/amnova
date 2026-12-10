package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// internalError logs err and answers with a 500 problem.
func internalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeProblem(w, http.StatusInternalServerError, "internal_error", "Something went wrong")
}

// badRequest logs err and answers with a 400 problem.
func badRequest(w http.ResponseWriter, r *http.Request, err error) {
	slog.WarnContext(r.Context(), "bad request", "method", r.Method, "path", r.URL.Path, "err", err)
	writeProblem(w, http.StatusBadRequest, "bad_request", "The request is malformed")
}

// writeProblem answers with a problem body in the RFC 9457 format.
func writeProblem(w http.ResponseWriter, status int, code, title string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(oapi.Problem{Code: code, Title: title})
}
