package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"ninimenu/internal/config"
	"ninimenu/internal/middleware"
	"testing"

	"github.com/gin-gonic/gin"
)

type testResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func performJSONRequest(router http.Handler, method string, path string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestAppLogin(t *testing.T) {
	middleware.ResetAuthRateLimiterForTest()
	gin.SetMode(gin.TestMode)
	config.C = config.Config{AppPassword: "app-secret", JWTSecret: "0123456789abcdef0123456789abcdef", JWTExpire: "1h"}

	r := gin.New()
	r.POST("/app/login", AppLogin)

	w := performJSONRequest(r, http.MethodPost, "/app/login", `{"password":"app-secret"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	var res testResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Code != 0 {
		t.Fatalf("code = %d, want 0", res.Code)
	}

	w = performJSONRequest(r, http.MethodPost, "/app/login", `{"password":"wrong"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	w = performJSONRequest(r, http.MethodPost, "/app/login", `{}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("missing password status = %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestAdminLoginAndAuthMiddleware(t *testing.T) {
	middleware.ResetAuthRateLimiterForTest()
	gin.SetMode(gin.TestMode)
	config.C = config.Config{
		AdminPassword: "admin-secret",
		JWTSecret:     "0123456789abcdef0123456789abcdef",
		JWTExpire:     "1h",
	}

	r := gin.New()
	r.POST("/admin/login", Login)
	r.GET("/admin/protected", middleware.AuthMiddleware(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := performJSONRequest(r, http.MethodPost, "/admin/login", `{"password":"wrong"}`)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("wrong admin password status = %d, want %d", w.Code, http.StatusUnauthorized)
	}

	w = performJSONRequest(r, http.MethodPost, "/admin/login", `{"password":"admin-secret"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("admin login status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	var res struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if res.Code != 0 || res.Data.Token == "" {
		t.Fatalf("login response missing token: %+v", res)
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/protected", nil)
	req.Header.Set("Authorization", "Bearer "+res.Data.Token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("protected status = %d, want %d; body=%s", w.Code, http.StatusOK, w.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/admin/protected", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}
