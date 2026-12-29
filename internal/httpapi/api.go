package httpapi

import (
	"crypto/sha256"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	"golang.org/x/time/rate"

	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

const basePath = "/api/v1"

const maxBodyBytes = 1 << 20

// Store is what the API needs from storage.
type Store interface {
	ApplicationStore
	CompanyStore
	PostingStore
	PersonStore
}

// api implements the operations in openapi.yaml.
type api struct {
	store        Store
	sessions     *scs.SessionManager
	passwordHash [sha256.Size]byte
	logins       *rate.Limiter
	now          func() time.Time
}

// NewAPI returns the API routes under /api/v1.
func NewAPI(store Store, sessions scs.Store, password string, now func() time.Time) http.Handler {
	sm := newSessionManager(sessions)
	a := &api{
		store:        store,
		sessions:     sm,
		passwordHash: sha256.Sum256([]byte(password)),
		logins:       newLoginLimiter(),
		now:          now,
	}
	strict := oapi.NewStrictHandlerWithOptions(a, nil, oapi.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  badRequest,
		ResponseErrorHandlerFunc: internalError,
	})

	mux := http.NewServeMux()
	// Matches unknown paths and methods
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeProblem(w, http.StatusNotFound, "not_found", "The path does not exist")
	})

	handler := oapi.HandlerWithOptions(strict, oapi.StdHTTPServerOptions{
		BaseURL:          basePath,
		BaseRouter:       mux,
		ErrorHandlerFunc: badRequest,
	})

	return logRequests(recoverPanics(rejectCrossOrigin(sm.LoadAndSave(a.requireLogin(http.MaxBytesHandler(handler, maxBodyBytes))))))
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
