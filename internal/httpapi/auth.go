package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"math"
	"net/http"
	"time"

	"golang.org/x/time/rate"

	"github.com/am-kenny/amnova/internal/httpapi/oapi"
)

// sessionAuthenticated is the session key for a successful login.
const sessionAuthenticated = "authenticated"

const loginPath = basePath + "/auth/login"

// newLoginLimiter allows 5 login attempts in a row, then one every 15 seconds.
func newLoginLimiter() *rate.Limiter {
	return rate.NewLimiter(rate.Every(15*time.Second), 5)
}

func (a *api) Login(ctx context.Context, req oapi.LoginRequestObject) (oapi.LoginResponseObject, error) {
	attempt := a.logins.Reserve()
	if wait := attempt.Delay(); wait > 0 {
		// Give the attempt back: this request is refused, not delayed
		attempt.Cancel()
		return oapi.Login429ApplicationProblemPlusJSONResponse{
			Body: oapi.Problem{
				Code:  "too_many_attempts",
				Title: "Too many login attempts, try again later",
			},
			Headers: oapi.Login429ResponseHeaders{RetryAfter: int(math.Ceil(wait.Seconds()))},
		}, nil
	}

	got := sha256.Sum256([]byte(req.Body.Password))
	if subtle.ConstantTimeCompare(got[:], a.passwordHash[:]) != 1 {
		return oapi.Login401ApplicationProblemPlusJSONResponse{
			Code:  "invalid_password",
			Title: "The password is wrong",
		}, nil
	}

	if err := a.sessions.RenewToken(ctx); err != nil {
		return nil, fmt.Errorf("renew session token: %w", err)
	}
	a.sessions.Put(ctx, sessionAuthenticated, true)

	return oapi.Login204Response{}, nil
}

func (a *api) Logout(ctx context.Context, _ oapi.LogoutRequestObject) (oapi.LogoutResponseObject, error) {
	if err := a.sessions.Destroy(ctx); err != nil {
		return nil, fmt.Errorf("destroy session: %w", err)
	}

	return oapi.Logout204Response{}, nil
}

// GetSession answers 204. Without a session requireLogin answers 401.
func (a *api) GetSession(_ context.Context, _ oapi.GetSessionRequestObject) (oapi.GetSessionResponseObject, error) {
	return oapi.GetSession204Response{}, nil
}

// requireLogin answers 401 to every request without a logged-in session, except the login path.
func (a *api) requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != loginPath && !a.sessions.GetBool(r.Context(), sessionAuthenticated) {
			writeProblem(w, http.StatusUnauthorized, "unauthorized", "Log in to continue")
			return
		}

		next.ServeHTTP(w, r)
	})
}
