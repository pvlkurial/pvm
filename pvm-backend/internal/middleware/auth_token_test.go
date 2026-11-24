package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example/pvm-backend/internal/models"
	"example/pvm-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret"

func signToken(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func newAuthedRouter() *gin.Engine {
	// No database: these requests are all rejected before the user lookup.
	authService := services.NewAuthService(nil, "", "", "", testSecret)
	router := gin.New()
	router.GET("/me", AuthMiddleware(authService), func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "reached")
	})
	return router
}

func TestAuthMiddlewareRejects(t *testing.T) {
	exp := time.Now().Add(time.Hour).Unix()
	cases := []struct {
		name   string
		header string
	}{
		{"no header", ""},
		{"not a bearer token", "Basic abc"},
		{"bad signature", "Bearer " + signToken(t, jwt.MapClaims{"user_id": "u", "role": "user", "exp": exp}) + "x"},
		// Plugin tokens only authorize the plugin routes.
		{"plugin token", "Bearer " + signToken(t, jwt.MapClaims{"user_id": "u", "name": "n", "role": models.RolePlugin, "exp": exp})},
		// Must be refused, not panic on the missing claim.
		{"token without user_id", "Bearer " + signToken(t, jwt.MapClaims{"role": "user", "exp": exp})},
		{"expired token", "Bearer " + signToken(t, jwt.MapClaims{"user_id": "u", "role": "user", "exp": time.Now().Add(-time.Hour).Unix()})},
	}

	router := newAuthedRouter()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/me", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status %d, want 401", rec.Code)
			}
		})
	}
}
