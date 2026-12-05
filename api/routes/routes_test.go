package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	handler := RegisterRoutes()
	for _, origin := range []string{
		"http://127.0.0.1:9245", "http://localhost:9245",
		"wails://localhost", "http://wails.localhost",
		"https://example.com", "http://localhost:9245.evil.example", "null", "",
	} {
		t.Run(origin, func(t *testing.T) {
			allowed := origin == "http://127.0.0.1:9245" || origin == "http://localhost:9245" ||
				origin == "wails://localhost" || origin == "http://wails.localhost"
			for _, method := range []string{http.MethodGet, http.MethodOptions} {
				// Invalid filtering exercises the real route without accessing the database.
				req := httptest.NewRequest(method, "/api/todos?completed=invalid", nil)
				req.Header.Set("Origin", origin)
				if method == http.MethodOptions {
					req.Header.Set("Access-Control-Request-Method", "POST")
					req.Header.Set("Access-Control-Request-Headers", "content-type")
				}
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)

				wantOrigin := ""
				if allowed {
					wantOrigin = origin
				}
				if got := res.Header().Get("Access-Control-Allow-Origin"); got != wantOrigin {
					t.Errorf("%s: allowed origin = %q, want %q", method, got, wantOrigin)
				}
				if res.Header().Get("Vary") != "Origin" {
					t.Errorf("%s: missing Vary: Origin", method)
				}
				wantStatus := http.StatusBadRequest
				if method == http.MethodOptions {
					wantStatus = http.StatusNoContent
					if allowed && (!strings.Contains(res.Header().Get("Access-Control-Allow-Methods"), "POST") ||
						res.Header().Get("Access-Control-Allow-Headers") != "Content-Type") {
						t.Error("missing JSON POST preflight permissions")
					}
				}
				if res.Code != wantStatus {
					t.Errorf("%s: status = %d, want %d", method, res.Code, wantStatus)
				}
			}
		})
	}
}
