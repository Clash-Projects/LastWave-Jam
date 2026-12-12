package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Clash-Projects/lastwave-jam/internal/sync"
)

func TestBrowserClientRoutes(t *testing.T) {
	hub := sync.NewHub()
	mux := http.NewServeMux()
	NewHandler(hub).RegisterRoutes(mux)

	cases := []struct {
		path        string
		contentType string
		contains    string
	}{
		{"/listen", "text/html", "Listen together"},
		{"/manifest.webmanifest", "application/manifest+json", "\"start_url\""},
		{"/sw.js", "javascript", "lastwave-jam-v1"},
		{"/icon-192.png", "image/png", ""},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, want 200", tc.path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, tc.contentType) {
			t.Fatalf("%s: content type %q, want %q", tc.path, ct, tc.contentType)
		}
		if tc.contains != "" && !strings.Contains(rec.Body.String(), tc.contains) {
			t.Fatalf("%s: body missing %q", tc.path, tc.contains)
		}
	}
}
