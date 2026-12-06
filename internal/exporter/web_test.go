package exporter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStudyPanelServesPageAndAssets(t *testing.T) {
	handler := NewService(Config{Location: time.UTC, StaleAfter: time.Hour}).Handler()
	for path, want := range map[string]struct{ contentType, body string }{
		"/":          {"text/html; charset=utf-8", `<script type="module" src="study.mjs">`},
		"/study.css": {"text/css; charset=utf-8", "#calendar"},
		"/study.mjs": {"text/javascript; charset=utf-8", `fetch("activity?days=365"`},
	} {
		result := httptest.NewRecorder()
		handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, path, nil))
		if result.Code != http.StatusOK || result.Header().Get("Content-Type") != want.contentType {
			t.Fatalf("%s: status %d, content type %q", path, result.Code, result.Header().Get("Content-Type"))
		}
		if result.Header().Get("Cache-Control") != "no-cache" || !strings.Contains(result.Body.String(), want.body) {
			t.Fatalf("%s: wrong cache header or body", path)
		}
	}
}

func TestStudyPanelServesOnlyItsFiles(t *testing.T) {
	handler := NewService(Config{Location: time.UTC, StaleAfter: time.Hour}).Handler()
	for _, path := range []string{"/study.test.mjs", "/web/study.html", "/missing"} {
		result := httptest.NewRecorder()
		handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, path, nil))
		if result.Code != http.StatusNotFound {
			t.Fatalf("%s: status %d", path, result.Code)
		}
	}
}
