package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Port                  string
	Environment           string
	AllowedOrigins        []string
	AppPassword           string
	AdminPassword         string
	JWTSecret             string
	JWTExpire             string
	RepeatDays            int
	DBPath                string
	UploadDir             string
	BackupDir             string
	MaxUploadSize         int64
	CompressMaxDim        int
	JpegQuality           int
	AllowInsecureDefaults bool
}

const (
	DefaultAppPassword   = "nini123"
	DefaultAdminPassword = "nini123"
	DefaultJWTSecret     = "ninimenu-secret-key"
)

var C Config

func Load() {
	loadDotEnv()

	C = Config{
		Port:                  getEnv("PORT", "8080"),
		Environment:           strings.ToLower(getEnv("APP_ENV", getEnv("GIN_MODE", "development"))),
		AllowedOrigins:        parseCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		AppPassword:           getEnv("APP_PASSWORD", getEnv("ADMIN_PASSWORD", DefaultAppPassword)),
		AdminPassword:         getEnv("ADMIN_PASSWORD", DefaultAdminPassword),
		JWTSecret:             getEnv("JWT_SECRET", DefaultJWTSecret),
		JWTExpire:             getEnv("JWT_EXPIRE", "24h"),
		RepeatDays:            3,
		DBPath:                getEnv("DB_PATH", "data/ninimenu.db"),
		UploadDir:             getEnv("UPLOAD_DIR", "uploads"),
		BackupDir:             getEnv("BACKUP_DIR", "uploads_backup"),
		MaxUploadSize:         int64(getEnvInt("MAX_UPLOAD_SIZE_MB", 5)) * 1024 * 1024,
		CompressMaxDim:        getEnvInt("COMPRESS_MAX_DIM", 1200),
		JpegQuality:           getEnvInt("JPEG_QUALITY", 85),
		AllowInsecureDefaults: getEnv("ALLOW_INSECURE_DEFAULTS", "") == "true",
	}
	if v := os.Getenv("REPEAT_DAYS"); v != "" {
		var d int
		if _, err := fmt.Sscanf(v, "%d", &d); err == nil && d > 0 {
			C.RepeatDays = d
		}
	}
}

func IsProduction() bool {
	return C.Environment == "production" || C.Environment == "prod"
}

func ValidateStartup() error {
	insecureDefaultsAllowed := C.AllowInsecureDefaults && !IsProduction()

	if C.AppPassword == "" || C.AppPassword == DefaultAppPassword {
		if !insecureDefaultsAllowed {
			return fmt.Errorf("必须设置非默认 APP_PASSWORD；本地开发如需使用默认值，请显式设置 ALLOW_INSECURE_DEFAULTS=true")
		}
	}
	if C.AdminPassword == "" || C.AdminPassword == DefaultAdminPassword {
		if !insecureDefaultsAllowed {
			return fmt.Errorf("必须设置非默认 ADMIN_PASSWORD；本地开发如需使用默认值，请显式设置 ALLOW_INSECURE_DEFAULTS=true")
		}
	}
	if C.JWTSecret == "" || C.JWTSecret == DefaultJWTSecret || len(C.JWTSecret) < 32 {
		if !insecureDefaultsAllowed {
			return fmt.Errorf("必须设置长度至少 32 位且非默认的 JWT_SECRET；本地开发如需使用默认值，请显式设置 ALLOW_INSECURE_DEFAULTS=true")
		}
	}
	if IsProduction() && (len(C.AllowedOrigins) == 0 || contains(C.AllowedOrigins, "*")) {
		return fmt.Errorf("生产环境必须设置明确的 ALLOWED_ORIGINS，不能使用 *")
	}
	return nil
}

func loadDotEnv() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	exeDir := filepath.Dir(exePath)
	for _, name := range []string{".env", "env.bak"} {
		p := filepath.Join(exeDir, name)
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if os.Getenv(k) == "" {
				os.Setenv(k, v)
			}
		}
		break
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return fallback
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
