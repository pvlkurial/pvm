package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// publicWrites are the only non-GET routes reachable without a site session:
// the login flow, and callers that authenticate some other way.
var publicWrites = map[string]bool{
	"POST /auth/callback":     true, // exchanges a Trackmania OAuth code
	"POST /auth/plugin":       true, // exchanges an Openplanet token
	"POST /patreon/webhook":   true, // signed by Patreon
	"POST /plugin/records/pb": true, // plugin token, checked below
}

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_SECRET_KEY", "test-secret")

	// No database: every request below is rejected by middleware before any
	// handler could touch one.
	router := gin.New()
	routes := Routes{Engine: router}
	routes.InitRoutes()
	return router
}

// TestWriteRoutesRequireAuthentication sends every route that changes data
// without credentials and expects it to be refused.
func TestWriteRoutesRequireAuthentication(t *testing.T) {
	router := newTestRouter(t)

	for _, route := range router.Routes() {
		if route.Method == http.MethodGet {
			continue
		}
		key := route.Method + " " + route.Path
		if publicWrites[key] && key != "POST /plugin/records/pb" {
			continue
		}

		path := strings.NewReplacer(
			":mappack_id", "some-mappack",
			":track_id", "some-track",
			":user_id", "some-user",
			":id", "1",
		).Replace(route.Path)

		req := httptest.NewRequest(route.Method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without credentials: status %d, want 401", key, rec.Code)
		}
	}
}

// TestPublicRoutesAreKnown fails when a new non-GET route is added without
// authentication, unless it is deliberately listed in publicWrites.
func TestPublicRoutesAreKnown(t *testing.T) {
	router := newTestRouter(t)

	seen := map[string]bool{}
	for _, route := range router.Routes() {
		seen[route.Method+" "+route.Path] = true
	}
	for key := range publicWrites {
		if !seen[key] {
			t.Errorf("publicWrites lists %q, which is not a route", key)
		}
	}
}
