package config

import "testing"

func TestValidateStartupAllowsExplicitDevelopmentDefaults(t *testing.T) {
	C = Config{
		Environment:           "development",
		AppPassword:           DefaultAppPassword,
		AdminPassword:         DefaultAdminPassword,
		JWTSecret:             DefaultJWTSecret,
		AllowedOrigins:        []string{"*"},
		AllowInsecureDefaults: true,
	}

	if err := ValidateStartup(); err != nil {
		t.Fatalf("ValidateStartup() with explicit development defaults returned error: %v", err)
	}
}

func TestValidateStartupRejectsImplicitDevelopmentDefaults(t *testing.T) {
	C = Config{
		Environment:    "development",
		AppPassword:    DefaultAppPassword,
		AdminPassword:  DefaultAdminPassword,
		JWTSecret:      DefaultJWTSecret,
		AllowedOrigins: []string{"http://localhost:5173"},
	}

	if err := ValidateStartup(); err == nil {
		t.Fatalf("ValidateStartup() should reject default credentials unless explicitly allowed")
	}
}

func TestValidateStartupRejectsProductionDefaults(t *testing.T) {
	C = Config{
		Environment:    "production",
		AppPassword:    DefaultAppPassword,
		AdminPassword:  "secure-admin-password",
		JWTSecret:      "0123456789abcdef0123456789abcdef",
		AllowedOrigins: []string{"https://example.com"},
	}

	if err := ValidateStartup(); err == nil {
		t.Fatalf("ValidateStartup() should reject default APP_PASSWORD in production")
	}

	C.AppPassword = "secure-app-password"
	C.AdminPassword = DefaultAdminPassword
	if err := ValidateStartup(); err == nil {
		t.Fatalf("ValidateStartup() should reject default ADMIN_PASSWORD in production")
	}

	C.AdminPassword = "secure-admin-password"
	C.JWTSecret = DefaultJWTSecret
	if err := ValidateStartup(); err == nil {
		t.Fatalf("ValidateStartup() should reject default JWT_SECRET in production")
	}

	C.JWTSecret = "too-short"
	if err := ValidateStartup(); err == nil {
		t.Fatalf("ValidateStartup() should reject short JWT_SECRET in production")
	}

	C.JWTSecret = "0123456789abcdef0123456789abcdef"
	C.AllowedOrigins = []string{"*"}
	if err := ValidateStartup(); err == nil {
		t.Fatalf("ValidateStartup() should reject wildcard ALLOWED_ORIGINS in production")
	}
}

func TestValidateStartupAcceptsSecureProductionConfig(t *testing.T) {
	C = Config{
		Environment:    "production",
		AppPassword:    "secure-app-password",
		AdminPassword:  "secure-admin-password",
		JWTSecret:      "0123456789abcdef0123456789abcdef",
		AllowedOrigins: []string{"https://example.com"},
	}

	if err := ValidateStartup(); err != nil {
		t.Fatalf("ValidateStartup() returned error for secure production config: %v", err)
	}
}

func TestParseCSVTrimsAndDropsEmptyValues(t *testing.T) {
	got := parseCSV(" https://a.example, ,https://b.example ")
	want := []string{"https://a.example", "https://b.example"}
	if len(got) != len(want) {
		t.Fatalf("parseCSV length = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parseCSV[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
