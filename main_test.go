package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSiteRoutes(t *testing.T) {
	mux := newMux(false)

	tests := []struct {
		method   string
		path     string
		status   int
		contains string
	}{
		{"GET", "/", http.StatusOK, `<section id="case-studies">`},
		{"HEAD", "/", http.StatusOK, ""},
		{"GET", "/nope", http.StatusNotFound, "404 Not Found"},
		{"GET", "/index.html", http.StatusNotFound, "404 Not Found"},
		{"GET", "/static/fonts/roboto-mono-latin-wght-normal.woff2", http.StatusOK, ""},
		{"GET", "/static/fonts/", http.StatusNotFound, "404 Not Found"},
		{"GET", "/static/nope.css", http.StatusNotFound, ""},
		{"GET", "/blog/no-such-post", http.StatusNotFound, "404 Not Found"},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.status {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.path, rec.Code, tt.status)
		}
		body, _ := io.ReadAll(rec.Body)
		if tt.contains != "" && !strings.Contains(string(body), tt.contains) {
			t.Errorf("%s %s: body missing %q", tt.method, tt.path, tt.contains)
		}
	}
}

func TestFooterListsCaseStudies(t *testing.T) {
	mux := newMux(false)
	rec := httptest.NewRecorder()
	// The 404 page has no case study cards, so any post links come from the footer.
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/nope", nil))
	body := rec.Body.String()
	for _, p := range caseStudies(visiblePosts(posts, false)) {
		if !strings.Contains(body, `href="`+p.Path()+`"`) {
			t.Errorf("footer missing link to %s", p.Path())
		}
	}
}

func TestStaticCacheHeader(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux(false).ServeHTTP(rec, httptest.NewRequest("GET", "/static/fonts/roboto-mono-latin-wght-normal.woff2", nil))
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=604800" {
		t.Errorf("Cache-Control = %q", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "font/woff2" {
		t.Errorf("Content-Type = %q", got)
	}
}

func TestRenderTemplateErrorIsGeneric(t *testing.T) {
	rec := httptest.NewRecorder()
	render(rec, http.StatusOK, "no-such-template", nil)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "no-such-template") {
		t.Error("error details leaked to the response")
	}
}
