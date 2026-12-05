package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ArminDashti/knowledge-center-api/internal/config"
	"github.com/ArminDashti/knowledge-center-api/internal/data"
	"github.com/ArminDashti/knowledge-center-api/internal/db"
	"github.com/ArminDashti/knowledge-center-api/internal/handlers"
	"github.com/ArminDashti/knowledge-center-api/internal/scraper"
	"github.com/ArminDashti/knowledge-center-api/internal/store"
	"github.com/ArminDashti/knowledge-center-api/internal/worker"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer conn.Close()

	if err := db.Migrate(ctx, conn); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES ('invite_code', ?)
		ON CONFLICT (key) DO NOTHING
	`, cfg.InviteCode); err != nil {
		log.Fatalf("seed invite code: %v", err)
	}
	if cfg.AdminEmail != "" {
		if _, err := conn.ExecContext(ctx, `
			UPDATE users SET is_admin = 1 WHERE LOWER(email) = LOWER(?)
		`, cfg.AdminEmail); err != nil {
			log.Fatalf("promote admin: %v", err)
		}
	}

	countries, err := data.Load()
	if err != nil {
		log.Fatalf("load countries: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(cfg.UploadDir, "avatars"), 0o755); err != nil {
		log.Fatalf("upload dir: %v", err)
	}

	st := store.New(conn)
	sc := scraper.New()
	w := worker.New(st, sc, 64)
	w.Start(ctx)

	r := gin.Default()
	api := handlers.New(st, w, conn, cfg, countries)
	r.Use(api.RecordVisit())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.Static("/uploads", cfg.UploadDir)
	api.Register(r)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("starting HTTP server on %s (db %s)", cfg.HTTPAddr, cfg.DBPath)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()
	log.Printf("ready on %s", cfg.HTTPAddr)

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
