package webui_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/am-kenny/amnova/internal/webui"
)

const (
	indexBody  = "<!doctype html><title>AmNova</title>"
	scriptBody = "console.log('app')"
)

// built is a web build with an index, a hashed asset and a root file
var built = fstest.MapFS{
	"index.html":           {Data: []byte(indexBody)},
	"assets/index-a1b2.js": {Data: []byte(scriptBody)},
	"favicon.svg":          {Data: []byte("<svg></svg>")},
}

// serve sends one request to the handler for fsys and returns the recorded response
func serve(fsys fs.FS, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	webui.Handler(fsys).ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestServesFiles(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		wantBody  string
		wantType  string
		wantCache string
	}{
		{"root is the index", "/", indexBody, "text/html", "no-cache"},
		{"hashed asset", "/assets/index-a1b2.js", scriptBody, "javascript", "public, max-age=31536000, immutable"},
		{"root file", "/favicon.svg", "<svg></svg>", "image/svg+xml", "no-cache"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(built, http.MethodGet, tt.path)

			if rec.Code != http.StatusOK {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
			if got := rec.Header().Get("Content-Type"); !strings.Contains(got, tt.wantType) {
				t.Errorf("Content-Type = %q, want it to contain %q", got, tt.wantType)
			}
			if got := rec.Header().Get("Cache-Control"); got != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
			}
		})
	}
}

func TestIndexByNameRedirectsToRoot(t *testing.T) {
	rec := serve(built, http.MethodGet, "/index.html")

	if rec.Code != http.StatusMovedPermanently {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMovedPermanently)
	}
	if got := rec.Header().Get("Location"); got != "./" {
		t.Errorf("Location = %q, want %q", got, "./")
	}
}

func TestFallback(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantIndex  bool
		wantType   string
		wantCache  string
	}{
		{"client route", "/applications/42", http.StatusOK, true, "text/html", "no-cache"},
		{"directory", "/assets", http.StatusOK, true, "text/html", "no-cache"},
		{"missing asset", "/assets/index-old.js", http.StatusNotFound, false, "text/plain", ""},
		{"missing root file", "/robots.txt", http.StatusNotFound, false, "text/plain", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(built, http.MethodGet, tt.path)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if gotIndex := rec.Body.String() == indexBody; gotIndex != tt.wantIndex {
				t.Errorf("served index = %t, want %t", gotIndex, tt.wantIndex)
			}
			if got := rec.Header().Get("Content-Type"); !strings.Contains(got, tt.wantType) {
				t.Errorf("Content-Type = %q, want it to contain %q", got, tt.wantType)
			}
			if got := rec.Header().Get("Cache-Control"); got != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
			}
		})
	}
}

func TestMethods(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		wantStatus int
	}{
		{"GET", http.MethodGet, http.StatusOK},
		{"HEAD", http.MethodHead, http.StatusOK},
		{"POST", http.MethodPost, http.StatusMethodNotAllowed},
		{"DELETE", http.MethodDelete, http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(built, tt.method, "/applications/42")

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusMethodNotAllowed {
				if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
					t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
				}
			}
		})
	}
}

func TestNotBuilt(t *testing.T) {
	empty := fstest.MapFS{}

	t.Run("page path", func(t *testing.T) {
		rec := serve(empty, http.MethodGet, "/")

		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
		if !strings.Contains(rec.Body.String(), "npm run build") {
			t.Errorf("body = %q, want it to mention npm run build", rec.Body.String())
		}
	})

	t.Run("asset path", func(t *testing.T) {
		rec := serve(empty, http.MethodGet, "/assets/index-a1b2.js")

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})
}
