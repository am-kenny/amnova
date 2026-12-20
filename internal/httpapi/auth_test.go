package httpapi_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// loginBody is the JSON body of a login with the password
func loginBody(password string) string {
	return fmt.Sprintf(`{"password":%q}`, password)
}

// sessionCookie returns the session cookie the response sets, or nil
func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "amnova_session" {
			return c
		}
	}
	return nil
}

// login logs in to h and returns the session cookie
func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	rec := serve(t, h, http.MethodPost, "/api/v1/auth/login", loginBody(password))
	c := sessionCookie(rec)
	if rec.Code != http.StatusNoContent || c == nil {
		t.Fatalf("login: status %d, cookie %v: %s", rec.Code, c, rec.Body)
	}
	return c
}

func TestLogin(t *testing.T) {
	rec := serve(t, newAPI(&fakeStore{}), http.MethodPost, "/api/v1/auth/login", loginBody(password))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
	}
	if c := sessionCookie(rec); c == nil || c.Value == "" {
		t.Errorf("no session cookie in %q", rec.Header().Values("Set-Cookie"))
	}
}

func TestLoginWrongPassword(t *testing.T) {
	for _, pw := range []string{"wrong", ""} {
		t.Run(strconv.Quote(pw), func(t *testing.T) {
			rec := serve(t, newAPI(&fakeStore{}), http.MethodPost, "/api/v1/auth/login", loginBody(pw))

			wantProblem(t, rec, http.StatusUnauthorized, "invalid_password")
			if c := sessionCookie(rec); c != nil {
				t.Errorf("session cookie set: %v", c)
			}
		})
	}
}

func TestLoginLimit(t *testing.T) {
	h := newAPI(&fakeStore{})
	for range 5 {
		serve(t, h, http.MethodPost, "/api/v1/auth/login", loginBody("wrong"))
	}

	// Even the right password waits once the attempts are used up
	rec := serve(t, h, http.MethodPost, "/api/v1/auth/login", loginBody(password))

	wantProblem(t, rec, http.StatusTooManyRequests, "too_many_attempts")
	if wait, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || wait < 1 || wait > 15 {
		t.Errorf("Retry-After = %q, want 1 to 15 seconds", rec.Header().Get("Retry-After"))
	}
}

func TestLogout(t *testing.T) {
	h := newAPI(&fakeStore{})
	cookie := login(t, h)

	rec := serve(t, h, http.MethodPost, "/api/v1/auth/logout", "", cookie)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
	}
	if c := sessionCookie(rec); c == nil || c.MaxAge >= 0 {
		t.Errorf("session cookie not cleared: %v", c)
	}

	// The old cookie no longer opens the API
	rec = serve(t, h, http.MethodGet, "/api/v1/applications", "", cookie)

	wantProblem(t, rec, http.StatusUnauthorized, "unauthorized")
}

func TestSession(t *testing.T) {
	h := newAPI(&fakeStore{})
	cookie := login(t, h)

	rec := serve(t, h, http.MethodGet, "/api/v1/auth/session", "", cookie)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
	}
}

func TestLoginRequired(t *testing.T) {
	tests := []struct {
		name, method, path string
	}{
		{"read", http.MethodGet, "/api/v1/applications"},
		{"logout", http.MethodPost, "/api/v1/auth/logout"},
		{"session", http.MethodGet, "/api/v1/auth/session"},
		{"unknown path", http.MethodGet, "/api/v1/jobs"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newAPI(&fakeStore{}), tt.method, tt.path, "")

			wantProblem(t, rec, http.StatusUnauthorized, "unauthorized")
		})
	}
}

func TestCrossOrigin(t *testing.T) {
	tests := []struct {
		name, header, value string
		allowed             bool
	}{
		{"same origin", "Sec-Fetch-Site", "same-origin", true},
		{"another site", "Sec-Fetch-Site", "cross-site", false},
		{"sibling subdomain", "Sec-Fetch-Site", "same-site", false},
		{"another origin from an older browser", "Origin", "https://evil.example", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(loginBody(password)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(tt.header, tt.value)
			newAPI(&fakeStore{}).ServeHTTP(rec, req)

			if !tt.allowed {
				wantProblem(t, rec, http.StatusForbidden, "cross_origin")
				return
			}
			if rec.Code != http.StatusNoContent {
				t.Errorf("status = %d, want %d: %s", rec.Code, http.StatusNoContent, rec.Body)
			}
		})
	}
}
