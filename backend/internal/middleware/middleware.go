package middleware

import (
	"fmt"
	"net/http"
	"ninimenu/internal/config"
	"ninimenu/internal/utils"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func parseTokenRole(rawToken string) (string, bool) {
	token, err := jwt.Parse(rawToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("意外的签名算法: %v", token.Header["alg"])
		}
		return []byte(config.C.JWTSecret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid {
		return "", false
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", false
	}
	role, _ := claims["role"].(string)
	return role, role != ""
}

func parseAdminToken(rawToken string) bool {
	role, ok := parseTokenRole(rawToken)
	return ok && role == "admin"
}

func parseAppToken(rawToken string) bool {
	role, ok := parseTokenRole(rawToken)
	return ok && (role == "app" || role == "admin")
}

func bearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}
	return parts[1]
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawToken := bearerToken(c)
		if rawToken == "" {
			utils.Unauthorized(c, "未提供认证Token")
			c.Abort()
			return
		}

		if !parseAdminToken(rawToken) {
			utils.Unauthorized(c, "Token无效或已过期")
			c.Abort()
			return
		}

		c.Next()
	}
}

type authFailureEntry struct {
	Count      int
	FirstSeen  time.Time
	BlockedTil time.Time
}

const (
	authFailureWindow = 5 * time.Minute
	authBlockDuration = 5 * time.Minute
	authFailureLimit  = 5
)

var (
	authFailureMu sync.Mutex
	authFailures  = map[string]authFailureEntry{}
)

func authFailureKey(c *gin.Context, scope string) string {
	return c.ClientIP() + "|" + scope
}

func IsAuthRateLimited(c *gin.Context, scope string) bool {
	authFailureMu.Lock()
	defer authFailureMu.Unlock()

	key := authFailureKey(c, scope)
	entry, ok := authFailures[key]
	if !ok {
		return false
	}
	now := time.Now()
	if entry.BlockedTil.After(now) {
		return true
	}
	if now.Sub(entry.FirstSeen) > authFailureWindow {
		delete(authFailures, key)
	}
	return false
}

func RecordAuthFailure(c *gin.Context, scope string) {
	authFailureMu.Lock()
	defer authFailureMu.Unlock()

	key := authFailureKey(c, scope)
	now := time.Now()
	entry := authFailures[key]
	if entry.FirstSeen.IsZero() || now.Sub(entry.FirstSeen) > authFailureWindow {
		entry = authFailureEntry{FirstSeen: now}
	}
	entry.Count++
	if entry.Count >= authFailureLimit {
		entry.BlockedTil = now.Add(authBlockDuration)
	}
	authFailures[key] = entry
}

func ResetAuthFailures(c *gin.Context, scope string) {
	authFailureMu.Lock()
	defer authFailureMu.Unlock()
	delete(authFailures, authFailureKey(c, scope))
}

func ResetAuthRateLimiterForTest() {
	authFailureMu.Lock()
	defer authFailureMu.Unlock()
	authFailures = map[string]authFailureEntry{}
}

func RejectIfAuthRateLimited(c *gin.Context, scope string) bool {
	if !IsAuthRateLimited(c, scope) {
		return false
	}
	utils.Error(c, http.StatusTooManyRequests, 42900, "尝试次数过多，请稍后再试")
	c.Abort()
	return true
}

func AppAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if rawToken := bearerToken(c); rawToken != "" {
			if parseAppToken(rawToken) {
				c.Next()
				return
			}
			RecordAuthFailure(c, "app-token")
		}
		if RejectIfAuthRateLimited(c, "app-token") {
			return
		}

		appToken := c.GetHeader("X-App-Token")
		if appToken == "" {
			utils.Unauthorized(c, "请输入应用认证Token")
			c.Abort()
			return
		}
		if !parseAppToken(appToken) {
			RecordAuthFailure(c, "app-token")
			utils.Unauthorized(c, "应用认证Token无效或已过期")
			c.Abort()
			return
		}

		ResetAuthFailures(c, "app-token")
		c.Next()
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && allowedOrigin(origin) {
			if containsOrigin(config.C.AllowedOrigins, "*") && !config.IsProduction() {
				c.Header("Access-Control-Allow-Origin", "*")
			} else {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-App-Token")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func allowedOrigin(origin string) bool {
	if containsOrigin(config.C.AllowedOrigins, "*") {
		return !config.IsProduction()
	}
	return containsOrigin(config.C.AllowedOrigins, origin)
}

func containsOrigin(origins []string, target string) bool {
	for _, origin := range origins {
		if origin == target {
			return true
		}
	}
	return false
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		_ = duration
	}
}

func generateToken(role string) (string, error) {
	now := time.Now()
	duration, err := time.ParseDuration(config.C.JWTExpire)
	if err != nil {
		duration = 24 * time.Hour
	}

	claims := jwt.MapClaims{
		"role": role,
		"exp":  now.Add(duration).Unix(),
		"iat":  now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.C.JWTSecret))
}

func GenerateToken() (string, error) {
	return generateToken("admin")
}

func GenerateAppToken() (string, error) {
	return generateToken("app")
}

func CacheControlMiddleware(maxAge int) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d, immutable", maxAge))
		c.Next()
	}
}
