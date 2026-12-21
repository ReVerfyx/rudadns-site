package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPanelCanonicalHost(t *testing.T) {
	handler := secureHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, tc := range []struct {
		url      string
		status   int
		location string
		robots   string
	}{
		{"https://www.rudadns.online:443/privacy?a=1", 301, "https://rudadns.online/privacy?a=1", ""},
		{"http://www.rudadns.online/", 301, "https://rudadns.online/", ""},
		{"http://www.rudadns.online/.well-known/acme-challenge/test", 200, "", ""},
		{"https://dns.rudadns.online/", 200, "", ""},
		{"https://rudadns.online/", 200, "", ""},
		{"https://rudadns.online/api/check?probe=test", 200, "", "noindex"},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.url, nil))
		if w.Code != tc.status || w.Header().Get("Location") != tc.location || w.Header().Get("X-Robots-Tag") != tc.robots {
			t.Errorf("%s returned %d %v", tc.url, w.Code, w.Header())
		}
	}
}
