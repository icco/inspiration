package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestContentSecurityPolicy(t *testing.T) {
	h := router(zap.NewNop().Sugar(), nil)
	for _, path := range []string{"/", "/about"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://mood.example.com"+path, nil))
		if got := rec.Header().Get("Content-Security-Policy"); got != csp {
			t.Errorf("%s: Content-Security-Policy = %q, want %q", path, got, csp)
		}
		if got := rec.Header().Get("Strict-Transport-Security"); got != "" {
			t.Errorf("%s: Strict-Transport-Security = %q, want empty", path, got)
		}
		if body := rec.Body.String(); strings.Contains(body, "<script>") || strings.Contains(body, `<script type="module">`) {
			t.Errorf("%s: inline script would be blocked by the CSP", path)
		}
	}
}
