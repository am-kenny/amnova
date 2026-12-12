package httpapi

import (
	"net/http"
	"time"

	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// Store is what the API needs from storage.
type Store interface {
	ApplicationStore
	CompanyStore
	PostingStore
}

// api implements the operations in openapi.yaml.
type api struct {
	store Store
	now   func() time.Time
}

// NewAPI returns the API routes under /api/v1.
func NewAPI(store Store, now func() time.Time) http.Handler {
	strict := oapi.NewStrictHandlerWithOptions(&api{store: store, now: now}, nil, oapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  badRequest,
		ResponseErrorHandlerFunc: internalError,
	})

	mux := http.NewServeMux()
	// Matches unknown paths and methods
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeProblem(w, http.StatusNotFound, "not_found", "The path does not exist")
	})

	handler := oapi.HandlerWithOptions(strict, oapi.StdHTTPServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       mux,
		ErrorHandlerFunc: badRequest,
	})

	return logRequests(recoverPanics(handler))
}
