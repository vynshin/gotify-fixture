package router_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gotify/server/v2/config"
	"github.com/gotify/server/v2/database"
	"github.com/gotify/server/v2/model"
	"github.com/gotify/server/v2/router"
)

func newTestEngine() (http.Handler, func()) {
	db := database.New()
	conf := &config.Configuration{
		Server: config.Server{
			TrustedProxies: []string{},
			Stream: config.Stream{
				PingPeriodSeconds: 45,
			},
		},
		UploadedImagesDir: "data/images/",
		PassStrength:      10,
		Registration:      true,
	}
	vInfo := &model.VersionInfo{Version: "test"}

	g, closeFn := router.Create(db, vInfo, conf)
	return g, closeFn
}

// TestHealthRequiresNoAuth proves the router boots and that /health (a public
// route) is reachable without any authentication middleware blocking it.
func TestHealthRequiresNoAuth(t *testing.T) {
	engine, closeFn := newTestEngine()
	defer closeFn()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /health, got %d: %s", w.Code, w.Body.String())
	}
}

// TestCreateMessageRequiresAuth proves the RequireApplicationOrClient auth
// middleware is still correctly wired onto POST /message - an unauthenticated
// request must be rejected with 401, never silently accepted.
func TestCreateMessageRequiresAuth(t *testing.T) {
	engine, closeFn := newTestEngine()
	defer closeFn()

	w := httptest.NewRecorder()
	body := strings.NewReader(`{"message":"hi"}`)
	req := httptest.NewRequest(http.MethodPost, "/message", body)
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 from unauthenticated POST /message, got %d: %s", w.Code, w.Body.String())
	}
}

// TestVersionIsPublic proves a simple always-public route still works,
// confirming the router's basic routing (not just its auth gates) survived
// the OIDC-removal edit intact.
func TestVersionIsPublic(t *testing.T) {
	engine, closeFn := newTestEngine()
	defer closeFn()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 from /version, got %d: %s", w.Code, w.Body.String())
	}
}
