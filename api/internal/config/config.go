package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DBPath      string
	HTTPAddr    string
	CORSOrigins []string
	JWTSecret   string
	InviteCode  string
	AdminEmail  string
	UploadDir   string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		DBPath:      strings.TrimSpace(os.Getenv("SQLITE_PATH")),
		HTTPAddr:    strings.TrimSpace(os.Getenv("HTTP_ADDR")),
		CORSOrigins: defaultCORSOrigins(),
		JWTSecret:   strings.TrimSpace(os.Getenv("JWT_SECRET")),
		InviteCode:  strings.TrimSpace(os.Getenv("INVITE_CODE")),
		AdminEmail:  strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))),
		UploadDir:   strings.TrimSpace(os.Getenv("UPLOAD_DIR")),
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "data/knowledge.db"
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8091"
	}
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "dev-jwt-secret-change-me"
	}
	if cfg.InviteCode == "" {
		cfg.InviteCode = "knowledge"
	}
	if cfg.UploadDir == "" {
		cfg.UploadDir = "uploads"
	}
	if extra := splitCSV(os.Getenv("CORS_ORIGINS")); len(extra) > 0 {
		cfg.CORSOrigins = uniqueStrings(append(cfg.CORSOrigins, extra...))
	}
	return cfg
}

func defaultCORSOrigins() []string {
	return []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:4173",
		"http://127.0.0.1:4173",
		"http://localhost:4006",
		"http://127.0.0.1:4006",
		"http://localhost:5198",
		"http://127.0.0.1:5198",
	}
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func uniqueStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}
