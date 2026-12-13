package httpapi

import (
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"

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
func NewAPI(store Store, sessions scs.Store, now func() time.Time) http.Handler {
	sm := newSessionManager(sessions)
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

	return logRequests(recoverPanics(sm.LoadAndSave(handler)))
}

// newSessionManager returns the session manager of the API.
func newSessionManager(store scs.Store) *scs.SessionManager {
	sm := scs.New()
	sm.Store = store
	sm.Lifetime = 30 * 24 * time.Hour
	sm.IdleTimeout = 7 * 24 * time.Hour
	sm.Cookie.Name = "amnova_session"
	sm.Cookie.Secure = true
	sm.ErrorFunc = internalError

	return sm
}
