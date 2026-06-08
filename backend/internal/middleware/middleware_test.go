package middleware

import (
	"net/http"
	"net/http/httptest"
	"ninimenu/internal/config"
	"testing"

	"github.com/gin-gonic/gin"
)

func performCORSRequest(origin string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware())
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCORSMiddlewareAllowsConfiguredOrigin(t *testing.T) {
	config.C = config.Config{
		Environment:    "production",
		AllowedOrigins: []string{"https://menu.example.com"},
	}

	w := performCORSRequest("https://menu.example.com")
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://menu.example.com" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want configured origin", got)
	}
	if got := w.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("Vary = %q, want Origin", got)
	}
}

func TestCORSMiddlewareRejectsUnconfiguredOrigin(t *testing.T) {
	config.C = config.Config{
		Environment:    "production",
		AllowedOrigins: []string{"https://menu.example.com"},
	}

	w := performCORSRequest("https://evil.example.com")
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty for rejected origin", got)
	}
}

func TestCORSMiddlewareAllowsWildcardOnlyOutsideProduction(t *testing.T) {
	config.C = config.Config{
		Environment:    "development",
		AllowedOrigins: []string{"*"},
	}

	w := performCORSRequest("https://dev.example.com")
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want wildcard in development", got)
	}

	config.C.Environment = "production"
	w = performCORSRequest("https://dev.example.com")
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty for wildcard in production", got)
	}
}

func TestAppAuthMiddlewareRequiresJWTAndRejectsRawPassword(t *testing.T) {
	ResetAuthRateLimiterForTest()
	gin.SetMode(gin.TestMode)
	config.C = config.Config{
		AppPassword: "app-secret",
		JWTSecret:   "0123456789abcdef0123456789abcdef",
		JWTExpire:   "1h",
	}

	r := gin.New()
	r.GET("/api/protected", AppAuthMiddleware(), func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req.Header.Set("X-App-Token", config.C.AppPassword)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("raw app password status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	token, err := GenerateAppToken()
	if err != nil {
		t.Fatalf("generate app token: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("bearer app token status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	req.Header.Set("X-App-Token", token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("header app token status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}
