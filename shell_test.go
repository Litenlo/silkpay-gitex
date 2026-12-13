package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShellFramePolicy(t *testing.T) {
	for _, tc := range []struct{ name, value, directive string }{
		{"default", "", "frame-ancestors 'none'"},
		{"center", "http://127.0.0.1:4203", "frame-ancestors http://127.0.0.1:4203"},
		{"different-host", "http://localhost:4203", "frame-ancestors 'none'"},
		{"different-port", "http://127.0.0.1:4204", "frame-ancestors 'none'"},
		{"not-exact", "http://127.0.0.1:4203/", "frame-ancestors 'none'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SILKPAY_FRAME_ANCESTOR", tc.value)
			response := httptest.NewRecorder()
			newHandler(nil, "test").ServeHTTP(response, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/", nil))
			policy := response.Header().Get("Content-Security-Policy")
			if response.Code != http.StatusOK || !strings.Contains("; "+policy+";", "; "+tc.directive+";") {
				t.Fatalf("status = %d, policy = %q", response.Code, policy)
			}
		})
	}
}

func TestEquipmentPreviewRequiresSession(t *testing.T) {
	response := httptest.NewRecorder()
	newHandler(nil, "test").ServeHTTP(response, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/equipment", nil))
	if response.Code != http.StatusUnauthorized || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status = %d, cache policy = %q", response.Code, response.Header().Get("Cache-Control"))
	}
}
